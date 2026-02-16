
package main

import (
	// "time"
	// "net/http"
	// "github.com/gin-gonic/gin"
	"github.com/zaahidali/task_manager_api/router"
	
	
)

func main() {
	r := router.RoutInitializer()
	r.Run(":8000")
	
}