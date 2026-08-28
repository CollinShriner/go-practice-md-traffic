package handling

import (
	"github.com/gin-gonic/gin"
)

// This error handler applies to all controllers removing the burden of handling error responses from the controllers.
// In addition, this would also reduce code repitition if we had multiple controllers.
func GlobalErrorHandlerFunc() gin.HandlerFunc {
	return func(context *gin.Context) {
		// Allow pending handlers to run
		context.Next()

		// Return early if no errors
		if len(context.Errors) == 0 {
			return
		}

		// Grab last error to handle
		lastError := context.Errors.Last().Err

		// Handle custom HttpResponseError errors by returning a clean JSON response with the specified error code
		if httpResponseError, ok := lastError.(*HttpResponseError); ok {
			context.AbortWithStatusJSON(httpResponseError.StatusCode,
				gin.H{"status": httpResponseError.StatusCode, "message": httpResponseError.Message})
			return
		}

		// Default to Internal Server Error if non-HttpResponseError is returned
		context.AbortWithStatusJSON(500, gin.H{"status": 500, "message": lastError.Error()})
	}
}
