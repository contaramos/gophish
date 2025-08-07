package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator wraps the go-playground validator
type Validator struct {
	validate *validator.Validate
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Value   interface{} `json:"value"`
	Message string `json:"message"`
}

// ValidationErrors represents multiple validation errors
type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

func (ve ValidationErrors) Error() string {
	var messages []string
	for _, err := range ve.Errors {
		messages = append(messages, err.Message)
	}
	return strings.Join(messages, "; ")
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	validate := validator.New()
	
	// Register custom validation functions
	validate.RegisterValidation("price", validatePrice)
	validate.RegisterValidation("stock", validateStock)
	
	// Use JSON tag names for field names
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	
	return &Validator{validate: validate}
}

// ValidateStruct validates a struct and returns detailed error information
func (v *Validator) ValidateStruct(s interface{}) error {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}
	
	var validationErrors []ValidationError
	
	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range validationErrs {
			validationError := ValidationError{
				Field: fieldErr.Field(),
				Tag:   fieldErr.Tag(),
				Value: fieldErr.Value(),
				Message: getErrorMessage(fieldErr),
			}
			validationErrors = append(validationErrors, validationError)
		}
	} else {
		// Handle other types of errors
		return errors.New("validation failed: " + err.Error())
	}
	
	return ValidationErrors{Errors: validationErrors}
}

// getErrorMessage returns a user-friendly error message for validation errors
func getErrorMessage(fe validator.FieldError) string {
	field := fe.Field()
	tag := fe.Tag()
	param := fe.Param()
	value := fe.Value()
	
	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("%s must be at least %s characters long", field, param)
		}
		return fmt.Sprintf("%s must be at least %s", field, param)
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("%s must be at most %s characters long", field, param)
		}
		return fmt.Sprintf("%s must be at most %s", field, param)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "price":
		return fmt.Sprintf("%s must be a valid price (greater than 0)", field)
	case "stock":
		return fmt.Sprintf("%s must be a valid stock quantity (0 or greater)", field)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, param)
	case "unique":
		return fmt.Sprintf("%s must be unique", field)
	default:
		return fmt.Sprintf("%s is invalid (current value: %v)", field, value)
	}
}

// Custom validation functions

// validatePrice validates that a price is greater than 0
func validatePrice(fl validator.FieldLevel) bool {
	price := fl.Field().Float()
	return price > 0
}

// validateStock validates that stock is 0 or greater
func validateStock(fl validator.FieldLevel) bool {
	stock := fl.Field().Int()
	return stock >= 0
}

// ValidateRequired checks if a field is not empty/zero value
func ValidateRequired(value interface{}, fieldName string) error {
	v := reflect.ValueOf(value)
	
	switch v.Kind() {
	case reflect.String:
		if strings.TrimSpace(v.String()) == "" {
			return fmt.Errorf("%s is required", fieldName)
		}
	case reflect.Ptr:
		if v.IsNil() {
			return fmt.Errorf("%s is required", fieldName)
		}
	case reflect.Slice, reflect.Map, reflect.Array:
		if v.Len() == 0 {
			return fmt.Errorf("%s is required", fieldName)
		}
	default:
		if v.IsZero() {
			return fmt.Errorf("%s is required", fieldName)
		}
	}
	
	return nil
}

// ValidateRange validates that a numeric value is within a range
func ValidateRange(value interface{}, min, max float64, fieldName string) error {
	var num float64
	
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		num = float64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		num = float64(v.Uint())
	case reflect.Float32, reflect.Float64:
		num = v.Float()
	default:
		return fmt.Errorf("%s must be a numeric value", fieldName)
	}
	
	if num < min {
		return fmt.Errorf("%s must be at least %g", fieldName, min)
	}
	
	if num > max {
		return fmt.Errorf("%s must be at most %g", fieldName, max)
	}
	
	return nil
}

// ValidateStringLength validates string length
func ValidateStringLength(value string, min, max int, fieldName string) error {
	length := len(strings.TrimSpace(value))
	
	if min > 0 && length < min {
		return fmt.Errorf("%s must be at least %d characters long", fieldName, min)
	}
	
	if max > 0 && length > max {
		return fmt.Errorf("%s must be at most %d characters long", fieldName, max)
	}
	
	return nil
}

// ValidateEmail validates email format
func ValidateEmail(email string) error {
	validate := validator.New()
	if err := validate.Var(email, "email"); err != nil {
		return errors.New("invalid email format")
	}
	return nil
}

// ValidateURL validates URL format
func ValidateURL(url string) error {
	validate := validator.New()
	if err := validate.Var(url, "url"); err != nil {
		return errors.New("invalid URL format")
	}
	return nil
}

// Global validator instance
var GlobalValidator = NewValidator()