package schema

import (
	"maps"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

type object map[string]any

func Handler() gin.HandlerFunc {
	spec := object{
		"openapi": "3.1.0",
		"info": object{
			"title":   "Pulse alert engine",
			"version": "1.0.0",
		},
		"security": []object{},
		"paths":    paths(),
		"components": object{
			"schemas": models(),
		},
	}

	return func(request *gin.Context) {
		request.JSON(http.StatusOK, spec)
	}
}

func ref(name string) object {
	return object{
		"$ref": "#/components/schemas/" + name,
	}
}

func record(fields object, optional ...string) object {
	result := object{
		"type":                 "object",
		"properties":           fields,
		"additionalProperties": false,
	}

	required := slices.Sorted(maps.Keys(fields))
	required = slices.DeleteFunc(required, func(field string) bool {
		return slices.Contains(optional, field)
	})
	if len(required) > 0 {
		result["required"] = required
	}

	return result
}

func list(items object, minimum int) object {
	return object{
		"type":     "array",
		"items":    items,
		"minItems": minimum,
	}
}

func text() object {
	return object{
		"type": "string",
	}
}

func timestamp() object {
	return object{
		"type":   "string",
		"format": "date-time",
	}
}
