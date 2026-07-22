package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"validade-facil/backend/internal/core/domain"
)

type ProductRepository struct{ db *sql.DB }

func NewProductRepository(db *sql.DB) *ProductRepository { return &ProductRepository{db: db} }

func (r *ProductRepository) List(ctx context.Context, userID string, filter domain.ProductFilter) ([]domain.Product, error) {
	query := `
			select 
					p.id,
					p.codigodebarras as barcode,
					p.nome as name,
					e.quantidade as quantity,
					l.datadevalidade as validUntil,
					l.lote as lotCode,
					f.url as imageURL,
					p.datadecadastro as createdAt,
					p.datadaultimaalteracao as updatedAt
				from dbo.produtobase p 
					inner join dbo.estoque e on e.idsetordeestoque = '3e9097ef-e63b-46d6-ad49-cb4863432aaa'
					left join dbo.fotodoproduto f on f.idproduto = p.id
					left join dbo.lotedoproduto l on l.idproduto = p.id
						where e.idempresa ='9ae22252-36cf-4c79-b8f1-b9c848a9d906'`

	args := []any{}
	if filter.Barcode != "" {
		args = append(args, filter.Barcode)
		query += fmt.Sprintf(" AND p.codigodebarras = $%d", len(args))
	}

	if filter.Query != "" {
		args = append(args, "%"+filter.Query+"%")
		query += fmt.Sprintf(" AND (p.nome ILIKE $%d OR p.codigodebarras ILIKE $%d)", len(args), len(args))
	}
	query += ` ORDER BY p.nome limit 500`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]domain.Product, 0)
	for rows.Next() {
		product, err := scanListedProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func (r *ProductRepository) Summary(ctx context.Context, userID string) (domain.ProductSummary, error) {
	const query = `
		WITH product_balances AS (
			SELECT
				p.id,
				p.valid_until,
				COALESCE(SUM(m.quantity_delta), 0)::int AS quantity
			FROM products p
			LEFT JOIN stock_movements m ON m.product_id = p.id
			WHERE p.user_id = $1 AND p.archived_at IS NULL
			GROUP BY p.id
		),
		lot_balances AS (
			SELECT
				l.id,
				l.product_id,
				l.valid_until,
				COALESCE(SUM(m.quantity_delta), 0)::int AS quantity
			FROM product_lots l
			JOIN products p ON p.id = l.product_id
			LEFT JOIN stock_movements m ON m.lot_id = l.id
			WHERE p.user_id = $1 AND p.archived_at IS NULL AND l.archived_at IS NULL
			GROUP BY l.id
		),
		lot_totals AS (
			SELECT product_id, COALESCE(SUM(quantity), 0)::int AS quantity
			FROM lot_balances
			GROUP BY product_id
		),
		expiration_items AS (
			SELECT valid_until, quantity
			FROM lot_balances
			WHERE quantity > 0
			UNION ALL
			SELECT pb.valid_until, GREATEST(pb.quantity - COALESCE(lt.quantity, 0), 0)::int AS quantity
			FROM product_balances pb
			LEFT JOIN lot_totals lt ON lt.product_id = pb.id
			WHERE GREATEST(pb.quantity - COALESCE(lt.quantity, 0), 0) > 0
		)
		SELECT
			(SELECT COUNT(*)::int FROM product_balances) AS total_products,
			(SELECT COALESCE(SUM(quantity), 0)::int FROM product_balances) AS total_units,
			(SELECT COUNT(*)::int FROM expiration_items WHERE quantity > 0 AND valid_until < CURRENT_DATE) AS expired,
			(SELECT COUNT(*)::int FROM expiration_items WHERE quantity > 0 AND valid_until >= CURRENT_DATE AND valid_until <= CURRENT_DATE + INTERVAL '7 days') AS expiring_in_7_days,
			(SELECT COUNT(*)::int FROM expiration_items WHERE quantity > 0 AND valid_until >= CURRENT_DATE AND valid_until <= CURRENT_DATE + INTERVAL '15 days') AS expiring_in_15_days,
			(SELECT COUNT(*)::int FROM product_balances WHERE quantity <= 5) AS low_stock`

	var summary domain.ProductSummary
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&summary.TotalProducts,
		&summary.TotalUnits,
		&summary.Expired,
		&summary.ExpiringIn7Days,
		&summary.ExpiringIn15Days,
		&summary.LowStock,
	)
	return summary, err
}

func (r *ProductRepository) Get(ctx context.Context, userID, productID string) (domain.Product, error) {
	return r.getWith(ctx, r.db, userID, productID)
}

func (r *ProductRepository) Create(ctx context.Context, userID string, input domain.CreateProductInput) (domain.Product, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()
	var productID string
	err = tx.QueryRowContext(ctx, `INSERT INTO products (user_id, barcode, name, valid_until, image_url)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')) RETURNING id`, userID, input.Barcode, input.Name, input.ValidUntil, input.ImageURL).Scan(&productID)
	if err != nil {
		return domain.Product{}, translateError(err)
	}
	var lotID string
	if input.LotCode != "" {
		lotID, err = ensureLot(ctx, tx, productID, input.LotCode, input.ValidUntil)
		if err != nil {
			return domain.Product{}, err
		}
	}
	if input.Quantity > 0 {
		if err := insertMovement(ctx, tx, productID, lotID, domain.MovementEntry, input.Quantity, "Estoque inicial do cadastro"); err != nil {
			return domain.Product{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return r.Get(ctx, userID, productID)
}

func (r *ProductRepository) Update(ctx context.Context, userID, productID string, input domain.UpdateProductInput) (domain.Product, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()
	if err := lockProduct(ctx, tx, userID, productID); err != nil {
		return domain.Product{}, err
	}
	sets := []string{"updated_at = now()"}
	args := []any{}
	add := func(column string, value any) {
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
	}
	if input.Barcode != nil {
		add("barcode", *input.Barcode)
	}
	if input.Name != nil {
		add("name", *input.Name)
	}
	if input.ValidUntil != nil {
		add("valid_until", *input.ValidUntil)
	}
	if input.ImageURL != nil {
		add("image_url", nullableString(*input.ImageURL))
	}
	args = append(args, productID, userID)
	query := fmt.Sprintf("UPDATE products SET %s WHERE id = $%d AND user_id = $%d", strings.Join(sets, ", "), len(args)-1, len(args))
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return domain.Product{}, translateError(err)
	}
	if input.LotCode != nil && *input.LotCode != "" {
		validity := ""
		if input.ValidUntil != nil {
			validity = *input.ValidUntil
		} else if err := tx.QueryRowContext(ctx, `SELECT valid_until::text FROM products WHERE id=$1`, productID).Scan(&validity); err != nil {
			return domain.Product{}, err
		}
		if _, err := ensureLot(ctx, tx, productID, *input.LotCode, validity); err != nil {
			return domain.Product{}, err
		}
	}
	if input.Quantity != nil {
		current, err := productBalance(ctx, tx, productID)
		if err != nil {
			return domain.Product{}, err
		}
		delta := *input.Quantity - current
		if delta != 0 {
			var lotStock int
			if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(m.quantity_delta),0)::int
				FROM stock_movements m JOIN product_lots l ON l.id=m.lot_id
				WHERE m.product_id=$1 AND l.archived_at IS NULL`, productID).Scan(&lotStock); err != nil {
				return domain.Product{}, err
			}
			if lotStock > 0 {
				return domain.Product{}, domain.ErrValidation
			}
			if err := insertMovement(ctx, tx, productID, "", domain.MovementManualCorrection, delta, "Correção manual de saldo pelo cadastro do produto"); err != nil {
				return domain.Product{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return r.Get(ctx, userID, productID)
}

func (r *ProductRepository) Archive(ctx context.Context, userID, productID string) error {
	result, err := r.db.ExecContext(ctx, `UPDATE products SET archived_at=now(), updated_at=now() WHERE id=$1 AND user_id=$2 AND archived_at IS NULL`, productID, userID)
	if err != nil {
		return err
	}
	return requireAffected(result)
}

func (r *ProductRepository) AddStock(ctx context.Context, userID, productID string, input domain.StockEntryInput) (domain.Product, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()
	if err := lockProduct(ctx, tx, userID, productID); err != nil {
		return domain.Product{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE products SET valid_until=$1, updated_at=now() WHERE id=$2`, input.ValidUntil, productID); err != nil {
		return domain.Product{}, err
	}
	lotID := ""
	if input.LotCode != "" {
		lotID, err = ensureLot(ctx, tx, productID, input.LotCode, input.ValidUntil)
		if err != nil {
			return domain.Product{}, err
		}
	}
	if err := insertMovement(ctx, tx, productID, lotID, domain.MovementEntry, input.Quantity, input.Reason); err != nil {
		return domain.Product{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return r.Get(ctx, userID, productID)
}

func (r *ProductRepository) RemoveStock(ctx context.Context, userID, productID string, input domain.StockOutputInput) (domain.Product, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()
	if err := lockProduct(ctx, tx, userID, productID); err != nil {
		return domain.Product{}, err
	}
	total, err := productBalance(ctx, tx, productID)
	if err != nil {
		return domain.Product{}, err
	}
	if total < input.Quantity {
		return domain.Product{}, domain.ErrInsufficientStock
	}
	if input.LotID != "" {
		if err := lockLot(ctx, tx, productID, input.LotID); err != nil {
			return domain.Product{}, err
		}
		balance, err := lotBalance(ctx, tx, input.LotID)
		if err != nil {
			return domain.Product{}, err
		}
		if balance < input.Quantity {
			return domain.Product{}, domain.ErrInsufficientStock
		}
		if err := insertMovement(ctx, tx, productID, input.LotID, domain.MovementExit, -input.Quantity, input.Reason); err != nil {
			return domain.Product{}, err
		}
	} else {
		lots, err := activeLotsForUpdate(ctx, tx, productID)
		if err != nil {
			return domain.Product{}, err
		}
		remaining := input.Quantity
		for _, lot := range lots {
			if remaining == 0 {
				break
			}
			balance, err := lotBalance(ctx, tx, lot)
			if err != nil {
				return domain.Product{}, err
			}
			amount := min(balance, remaining)
			if amount > 0 {
				if err := insertMovement(ctx, tx, productID, lot, domain.MovementExit, -amount, input.Reason); err != nil {
					return domain.Product{}, err
				}
				remaining -= amount
			}
		}
		if remaining > 0 {
			if err := insertMovement(ctx, tx, productID, "", domain.MovementExit, -remaining, input.Reason); err != nil {
				return domain.Product{}, err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE products SET updated_at=now() WHERE id=$1`, productID); err != nil {
		return domain.Product{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return r.Get(ctx, userID, productID)
}

func (r *ProductRepository) UpdateLotValidity(ctx context.Context, userID, lotID, validity string) error {
	result, err := r.db.ExecContext(ctx, `UPDATE product_lots l SET valid_until=$1, updated_at=now()
		FROM products p WHERE l.id=$2 AND l.product_id=p.id AND p.user_id=$3 AND l.archived_at IS NULL`, validity, lotID, userID)
	if err != nil {
		return err
	}
	return requireAffected(result)
}

func (r *ProductRepository) DiscardExpired(ctx context.Context, userID, productID, lotID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockProduct(ctx, tx, userID, productID); err != nil {
		return err
	}
	if lotID != "" {
		var validity time.Time
		if err := tx.QueryRowContext(ctx, `SELECT valid_until FROM product_lots WHERE id=$1 AND product_id=$2 AND archived_at IS NULL FOR UPDATE`, lotID, productID).Scan(&validity); err != nil {
			return translateNotFound(err)
		}
		if validity.Format("2006-01-02") >= time.Now().Format("2006-01-02") {
			return domain.ErrValidation
		}
		balance, err := lotBalance(ctx, tx, lotID)
		if err != nil {
			return err
		}
		if balance > 0 {
			if err := insertMovement(ctx, tx, productID, lotID, domain.MovementExpiredRemoval, -balance, "Remoção de lote vencido"); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE product_lots SET archived_at=now(), updated_at=now() WHERE id=$1`, lotID); err != nil {
			return err
		}
	} else {
		var validity time.Time
		if err := tx.QueryRowContext(ctx, `SELECT valid_until FROM products WHERE id=$1`, productID).Scan(&validity); err != nil {
			return err
		}
		if validity.Format("2006-01-02") >= time.Now().Format("2006-01-02") {
			return domain.ErrValidation
		}
		total, err := productBalance(ctx, tx, productID)
		if err != nil {
			return err
		}
		var lotsTotal int
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(m.quantity_delta),0)::int FROM stock_movements m WHERE m.product_id=$1 AND m.lot_id IS NOT NULL`, productID).Scan(&lotsTotal); err != nil {
			return err
		}
		direct := total - lotsTotal
		if direct > 0 {
			if err := insertMovement(ctx, tx, productID, "", domain.MovementExpiredRemoval, -direct, "Remoção de produto vencido sem lote"); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (r *ProductRepository) ListMovements(ctx context.Context, userID string, filter domain.MovementFilter) ([]domain.StockMovement, error) {
	query := `SELECT m.id, m.created_at, m.product_id, p.name, COALESCE(m.lot_id::text,''), COALESCE(l.code,''),
		COALESCE(l.valid_until::text,''), ABS(m.quantity_delta), m.quantity_delta, m.type, m.reason,
		m.balance_after_product, m.balance_after_lot
		FROM stock_movements m JOIN products p ON p.id=m.product_id LEFT JOIN product_lots l ON l.id=m.lot_id
		WHERE p.user_id=$1`
	args := []any{userID}
	add := func(condition string, value any) {
		args = append(args, value)
		query += fmt.Sprintf(" AND "+condition, len(args))
	}
	if filter.ProductID != "" {
		add("m.product_id=$%d", filter.ProductID)
	}
	if filter.LotID != "" {
		add("m.lot_id=$%d", filter.LotID)
	}
	if filter.StartDate != "" {
		add("m.created_at >= $%d::date", filter.StartDate)
	}
	if filter.EndDate != "" {
		add("m.created_at < ($%d::date + interval '1 day')", filter.EndDate)
	}
	query += " ORDER BY m.created_at DESC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.StockMovement, 0)
	for rows.Next() {
		var item domain.StockMovement
		var balance sql.NullInt64
		if err := rows.Scan(&item.ID, &item.CreatedAt, &item.ProductID, &item.ProductName, &item.LotID, &item.LotCode, &item.LotValidity, &item.Quantity, &item.QuantityDelta, &item.Type, &item.Reason, &item.BalanceAfterProduct, &balance); err != nil {
			return nil, err
		}
		if balance.Valid {
			value := int(balance.Int64)
			item.BalanceAfterLot = &value
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *ProductRepository) CurrentBalance(ctx context.Context, userID string, filter domain.MovementFilter) (int, error) {
	query := `SELECT COALESCE(SUM(m.quantity_delta),0)::int FROM stock_movements m JOIN products p ON p.id=m.product_id WHERE p.user_id=$1 AND p.archived_at IS NULL`
	args := []any{userID}
	if filter.ProductID != "" {
		args = append(args, filter.ProductID)
		query += fmt.Sprintf(" AND m.product_id=$%d", len(args))
	}
	if filter.LotID != "" {
		args = append(args, filter.LotID)
		query += fmt.Sprintf(" AND m.lot_id=$%d", len(args))
	}
	var balance int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&balance)
	return balance, err
}

type rowScanner interface{ Scan(...any) error }
type dbQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func scanListedProduct(row rowScanner) (domain.Product, error) {
	var product domain.Product
	var barcode sql.NullString
	var name sql.NullString
	var quantity sql.NullString
	var validity sql.NullString
	var lotCode sql.NullString
	var imageURL sql.NullString
	var createdAt sql.NullTime
	var updatedAt sql.NullTime
	err := row.Scan(
		&product.ID,
		&barcode,
		&name,
		&quantity,
		&validity,
		&lotCode,
		&imageURL,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return domain.Product{}, err
	}
	if validity.Valid {
		product.ValidUntil = validity.String
	}
	if barcode.Valid {
		product.Barcode = barcode.String
	}
	if name.Valid {
		product.Name = name.String
	}
	if quantity.Valid {
		value, err := strconv.ParseFloat(quantity.String, 64)
		if err != nil {
			return domain.Product{}, fmt.Errorf("scan product quantity: %w", err)
		}
		product.Quantity = int(value)
	}
	if lotCode.Valid {
		product.LotCode = lotCode.String
	}
	if imageURL.Valid {
		product.ImageURL = imageURL.String
	}
	if createdAt.Valid {
		product.CreatedAt = createdAt.Time
	}
	if updatedAt.Valid {
		product.UpdatedAt = updatedAt.Time
	} else if createdAt.Valid {
		product.UpdatedAt = createdAt.Time
	}
	product.Lots = []domain.ProductLot{}
	return product, nil
}

func scanProduct(row rowScanner) (domain.Product, error) {
	var product domain.Product
	var validity time.Time
	err := row.Scan(&product.ID, &product.Barcode, &product.Name, &product.ImageURL, &validity, &product.CreatedAt, &product.UpdatedAt, &product.ArchivedAt, &product.Quantity)
	product.ValidUntil = validity.Format("2006-01-02")
	product.Lots = []domain.ProductLot{}
	return product, err
}

func (r *ProductRepository) getWith(ctx context.Context, q dbQueryer, userID, productID string) (domain.Product, error) {
	row := q.QueryRowContext(ctx, `SELECT p.id, p.barcode, p.name, COALESCE(p.image_url,''), p.valid_until,
		p.created_at, p.updated_at, p.archived_at, COALESCE(SUM(m.quantity_delta),0)::int
		FROM products p LEFT JOIN stock_movements m ON m.product_id=p.id
		WHERE p.id=$1 AND p.user_id=$2 AND p.archived_at IS NULL GROUP BY p.id`, productID, userID)
	product, err := scanProduct(row)
	if err != nil {
		return domain.Product{}, translateNotFound(err)
	}
	if err := r.loadLots(ctx, q, &product); err != nil {
		return domain.Product{}, err
	}
	return product, nil
}

func (r *ProductRepository) loadLots(ctx context.Context, q dbQueryer, product *domain.Product) error {
	rows, err := q.QueryContext(ctx, `SELECT l.id, l.code, COALESCE(SUM(m.quantity_delta),0)::int, l.valid_until, l.created_at, l.updated_at
		FROM product_lots l LEFT JOIN stock_movements m ON m.lot_id=l.id
		WHERE l.product_id=$1 AND l.archived_at IS NULL GROUP BY l.id
		HAVING COALESCE(SUM(m.quantity_delta),0) > 0 ORDER BY l.valid_until, l.created_at`, product.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var lot domain.ProductLot
		var validity time.Time
		if err := rows.Scan(&lot.ID, &lot.Code, &lot.Quantity, &validity, &lot.CreatedAt, &lot.UpdatedAt); err != nil {
			return err
		}
		lot.ValidUntil = validity.Format("2006-01-02")
		product.Lots = append(product.Lots, lot)
	}
	if len(product.Lots) > 0 {
		product.ValidUntil = product.Lots[0].ValidUntil
		product.LotCode = product.Lots[0].Code
	}
	return rows.Err()
}

func lockProduct(ctx context.Context, tx *sql.Tx, userID, productID string) error {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM products WHERE id=$1 AND user_id=$2 AND archived_at IS NULL FOR UPDATE`, productID, userID).Scan(&id)
	return translateNotFound(err)
}

func lockLot(ctx context.Context, tx *sql.Tx, productID, lotID string) error {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM product_lots WHERE id=$1 AND product_id=$2 AND archived_at IS NULL FOR UPDATE`, lotID, productID).Scan(&id)
	return translateNotFound(err)
}

func activeLotsForUpdate(ctx context.Context, tx *sql.Tx, productID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM product_lots WHERE product_id=$1 AND archived_at IS NULL ORDER BY valid_until, created_at FOR UPDATE`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func ensureLot(ctx context.Context, tx *sql.Tx, productID, code, validity string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM product_lots WHERE product_id=$1 AND code=$2 AND archived_at IS NULL FOR UPDATE`, productID, code).Scan(&id)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE product_lots SET valid_until=$1, updated_at=now() WHERE id=$2`, validity, id)
		return id, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO product_lots (product_id, code, valid_until) VALUES ($1,$2,$3) RETURNING id`, productID, code, validity).Scan(&id)
	return id, translateError(err)
}

func insertMovement(ctx context.Context, tx *sql.Tx, productID, lotID string, movementType domain.MovementType, delta int, reason string) error {
	if delta == 0 {
		return nil
	}
	productBefore, err := productBalance(ctx, tx, productID)
	if err != nil {
		return err
	}
	productAfter := productBefore + delta
	if productAfter < 0 {
		return domain.ErrInsufficientStock
	}
	var lotAfter any
	var nullableLot any
	if lotID != "" {
		before, err := lotBalance(ctx, tx, lotID)
		if err != nil {
			return err
		}
		value := before + delta
		if value < 0 {
			return domain.ErrInsufficientStock
		}
		lotAfter, nullableLot = value, lotID
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO stock_movements (product_id, lot_id, type, quantity_delta, reason, balance_after_product, balance_after_lot)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`, productID, nullableLot, movementType, delta, reason, productAfter, lotAfter)
	return err
}

func productBalance(ctx context.Context, tx *sql.Tx, productID string) (int, error) {
	var balance int
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(quantity_delta),0)::int FROM stock_movements WHERE product_id=$1`, productID).Scan(&balance)
	return balance, err
}

func lotBalance(ctx context.Context, tx *sql.Tx, lotID string) (int, error) {
	var balance int
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(quantity_delta),0)::int FROM stock_movements WHERE lot_id=$1`, lotID).Scan(&balance)
	return balance, err
}

func translateError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrConflict
	}
	return err
}

func translateNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}
func requireAffected(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
