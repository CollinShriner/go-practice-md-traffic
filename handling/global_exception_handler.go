package handling

import (
	"github.com/gin-gonic/gin"
)

func GlobalErrorHandlerFunc() gin.HandlerFunc {
	return func(context *gin.Context) {
		context.Next()

		// return early if no errors
		if len(context.Errors) == 0 {
			return
		}

		lastError := context.Errors.Last().Err

		// handle custom HttpResponseError errors
		if httpResponseError, ok := lastError.(*HttpResponseError); ok {
			context.AbortWithStatusJSON(httpResponseError.StatusCode, gin.H{"status": httpResponseError.StatusCode, "message": httpResponseError.Message})
			return
		}

		// Default to Internal Server Error if non-HttpResponseError is returned
		context.AbortWithStatusJSON(500, gin.H{"status": 500, "message": lastError.Error()})
	}
}
