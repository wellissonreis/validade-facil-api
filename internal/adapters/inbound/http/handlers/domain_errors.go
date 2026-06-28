package handlers

import "validade-facil/backend/internal/core/domain"

func servicesValidationError() error   { return domain.ErrValidation }
func servicesUnauthorizedError() error { return domain.ErrUnauthorized }
