package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type SuccessResponse struct {
    Success bool        `json:"success"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
    Success bool        `json:"success"`
    Message string      `json:"message"`
    Errors  interface{} `json:"errors,omitempty"`
}

func OK(c echo.Context, message string, data interface{}) error {
    return c.JSON(http.StatusOK, SuccessResponse{
        Success: true,
        Message: message,
        Data:    data,
    })
}

func Created(c echo.Context, message string, data interface{}) error {
    return c.JSON(http.StatusCreated, SuccessResponse{
        Success: true,
        Message: message,
        Data:    data,
    })
}

func BadRequest(c echo.Context, message string, errs interface{}) error {
    return c.JSON(http.StatusBadRequest, ErrorResponse{
        Success: false,
        Message: message,
        Errors:  errs,
    })
}

func Unauthorized(c echo.Context, message string) error {
    return c.JSON(http.StatusUnauthorized, ErrorResponse{
        Success: false,
        Message: message,
    })
}

func Forbidden(c echo.Context, message string) error {
    return c.JSON(http.StatusForbidden, ErrorResponse{
        Success: false,
        Message: message,
    })
}

func NotFound(c echo.Context, message string) error {
    return c.JSON(http.StatusNotFound, ErrorResponse{
        Success: false,
        Message: message,
    })
}

func Conflict(c echo.Context, message string) error {
    return c.JSON(http.StatusConflict, ErrorResponse{
        Success: false,
        Message: message,
    })
}

func Internal(c echo.Context, message string) error {
    return c.JSON(http.StatusInternalServerError, ErrorResponse{
        Success: false,
        Message: message,
    })
}

func Custom(c echo.Context, status int, message string, data interface{}) error {
    return c.JSON(status, ErrorResponse{
        Success: false,
        Message: message,
        Errors:  data,
    })
}