package render

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"internal-image-generator/internal/api/lib/response"
	"internal-image-generator/internal/metrics"
	"internal-image-generator/internal/render"
	"internal-image-generator/internal/repository/template"
	"net/http"
	"strings"
)

type GenerateImageRequest struct {
	TemplateName string                 `json:"template"`
	TemplateData map[string]interface{} `json:"data"`
	ImageWidth   int                    `json:"width"`
	ImageHeight  int                    `json:"height"`
}

type GenerateImageResponse struct {
	ImageURL string `json:"image_url"`
}

func CreateHandler(database *sql.DB, storage render.Storage,
	imageRenderer *render.ImageRenderer) http.HandlerFunc {

	return func(writer http.ResponseWriter, request *http.Request) {

		requestData := &GenerateImageRequest{}
		decodeError := json.NewDecoder(request.Body).Decode(requestData)
		if decodeError != nil {
			response.GenerateError(writer,
				fmt.Sprintf("Invalid JSON format: %v", decodeError),
				http.StatusBadRequest)
			return
		}

		templateInfo, findError := template.FindByName(database, requestData.TemplateName)
		if templateInfo == nil {
			if findError == nil {
				response.GenerateError(writer,
					fmt.Sprintf("Template '%s' not found", requestData.TemplateName),
					http.StatusNotFound)
			} else {
				response.GenerateError(writer,
					fmt.Sprintf("Database error: %v", findError),
					http.StatusInternalServerError)
			}
			return
		}

		templateFields := parseTemplateFields(templateInfo)
		if templateFields == nil {
			response.GenerateError(writer,
				fmt.Sprintf("Invalid field format in template '%s'", templateInfo.Name),
				http.StatusInternalServerError)
			return
		}

		validationResult, validationMessage := validateRequestData(templateFields, requestData.TemplateData)
		if !validationResult {
			response.GenerateError(writer, validationMessage, http.StatusBadRequest)
			return
		}

		imageURL, renderError := imageRenderer.Process(
			storage,
			templateInfo.Name,
			templateInfo.Path,
			requestData.TemplateData,
			requestData.ImageWidth,
			requestData.ImageHeight,
		)

		if renderError != nil {
			metrics.Metrics.ImageGenFailuresTotal.WithLabelValues(
				templateInfo.Name, renderError.Error()).Inc()
			response.GenerateError(writer,
				fmt.Sprintf("Image generation failed: %v", renderError),
				http.StatusInternalServerError)
			return
		}

		sendSuccessResponse(writer, imageURL)
	}
}

func parseTemplateFields(templateInfo *template.Template) map[string]string {
	var fieldDefinitions map[string]string
	fieldData := strings.NewReader(templateInfo.Fields)

	if json.NewDecoder(fieldData).Decode(&fieldDefinitions) != nil {
		return nil
	}

	return fieldDefinitions
}

func validateRequestData(fieldDefinitions map[string]string,
	requestData map[string]interface{}) (bool, string) {

	for fieldName, expectedType := range fieldDefinitions {
		fieldValue, exists := requestData[fieldName]
		if !exists {
			return false, fmt.Sprintf("Missing required field: %s", fieldName)
		}

		if validationError := validateFieldType(fieldName, expectedType, fieldValue); validationError != "" {
			return false, validationError
		}
	}

	return true, ""
}

func validateFieldType(fieldName, expectedType string, value interface{}) string {
	switch expectedType {
	case "string":
		if _, valid := value.(string); !valid {
			return fmt.Sprintf("Field '%s' must be a string", fieldName)
		}

	case "[]string":
		arrayValue, valid := value.([]interface{})
		if !valid {
			return fmt.Sprintf("Field '%s' must be a string array", fieldName)
		}

		for index, item := range arrayValue {
			if _, itemValid := item.(string); !itemValid {
				return fmt.Sprintf("Field '%s[%d]' must be a string", fieldName, index)
			}
		}

	case "float64":
		if _, valid := value.(float64); !valid {
			return fmt.Sprintf("Field '%s' must be a number", fieldName)
		}

	case "[]float64":
		arrayValue, valid := value.([]interface{})
		if !valid {
			return fmt.Sprintf("Field '%s' must be a number array", fieldName)
		}

		for index, item := range arrayValue {
			if _, itemValid := item.(float64); !itemValid {
				return fmt.Sprintf("Field '%s[%d]' must be a number", fieldName, index)
			}
		}

	case "{}interface":
		return ""

	default:
		return fmt.Sprintf("Unknown type '%s' for field '%s'", expectedType, fieldName)
	}

	return ""
}

func sendSuccessResponse(writer http.ResponseWriter, imageURL string) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	responseData := GenerateImageResponse{ImageURL: imageURL}
	json.NewEncoder(writer).Encode(responseData)
}
