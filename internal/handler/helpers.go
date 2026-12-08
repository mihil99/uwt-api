package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

func bindURI(c *gin.Context, target any) bool {
	if err := c.ShouldBindUri(target); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid id parameter"})
		return false
	}
	return true
}

func bindAuthenticatedUser(c *gin.Context) bool {
	userId, err := getContextUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return false
	}
	ctx := domain.ContextWithUserID(c.Request.Context(), userId)
	c.Request = c.Request.WithContext(ctx)
	return true
}

func parsePagination(c *gin.Context) (*uint, *uint, bool) {
	limit, ok := parseUintQuery(c, "limit")
	if !ok {
		return nil, nil, false
	}
	offset, ok := parseUintQuery(c, "offset")
	if !ok {
		return nil, nil, false
	}
	return limit, offset, true
}

func parseUintQuery(c *gin.Context, key string) (*uint, bool) {
	value := c.Query(key)
	if value == "" {
		return nil, true
	}
	parsed, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid " + key + " parameter"})
		return nil, false
	}
	asUint := uint(parsed)
	return &asUint, true
}

func writeDomainError(c *gin.Context, err error, fallback string) {
	var validationErr *domain.ValidationError
	var conflictErr *domain.ConflictError
	var notFoundErr *domain.NotFoundError
	var forbiddenErr *domain.ForbiddenError
	var unauthorizedErr *domain.UnauthorizedError
	var internalErr *domain.InternalServerError

	switch {
	case errors.As(err, &validationErr):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.As(err, &conflictErr):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.As(err, &notFoundErr):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.As(err, &forbiddenErr):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.As(err, &unauthorizedErr):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.As(err, &internalErr):
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": fallback})
	}
}
