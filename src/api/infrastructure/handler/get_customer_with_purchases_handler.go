package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"poc-multi-conn-db/src/api/application/usecase"
	apperrors "poc-multi-conn-db/src/api/domain/err"
	"poc-multi-conn-db/src/api/infrastructure/handler/contract"
)

// GetCustomerWithPurchasesHandler handles HTTP requests for customer with purchases
type GetCustomerWithPurchasesHandler struct {
	useCase usecase.UseCase
}

// NewGetCustomerWithPurchasesHandler creates a new GetCustomerWithPurchasesHandler
func NewGetCustomerWithPurchasesHandler(useCase usecase.UseCase) *GetCustomerWithPurchasesHandler {
	return &GetCustomerWithPurchasesHandler{
		useCase: useCase,
	}
}

// Handle processes GET /api/v1/customers/:id
func (h *GetCustomerWithPurchasesHandler) Handle(c echo.Context) error {
	customerID := c.Param("id")

	// Validate input
	if customerID == "" {
		return c.JSON(http.StatusBadRequest, contract.ErrorResponse{
			Error:   "invalid_request",
			Message: "Customer ID is required",
		})
	}

	// Execute use case
	result, err := h.useCase.Execute(c.Request().Context(), customerID)
	if err != nil {
		if err == apperrors.ErrCustomerNotFound {
			return c.JSON(http.StatusNotFound, contract.ErrorResponse{
				Error:   "customer_not_found",
				Message: "Customer not found",
			})
		}
		return c.JSON(http.StatusServiceUnavailable, contract.ErrorResponse{
			Error:   "service_unavailable",
			Message: "Unable to connect to database",
		})
	}

	// Add warning header if present
	if result.Warning != "" {
		c.Response().Header().Set("X-Warning", result.Warning)
	}

	// Return successful response
	return c.JSON(http.StatusOK, contract.CustomerWithPurchasesResponse{
		Customer:  contract.ToCustomerDTO(result.Customer),
		Purchases: contract.ToPurchaseDTOs(result.Purchases),
	})
}
