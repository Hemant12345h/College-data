package routes

import (
	"Backend-api/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/students", handlers.CreateStudent) //Creating a students
	r.GET("/students", handlers.GetStudents)    //fetch students
	r.PUT("/students/:id", handlers.UpdateStudent)
	r.DELETE("/students/:id", handlers.DeleteStudent)

	// for Faculty

	r.POST("/faculty", handlers.CreateFaculty)
	r.GET("/faculty", handlers.GetFaculty)
	r.PUT("/faculty/:id", handlers.UpdateFaculty)
	r.DELETE("/faculty/:id", handlers.DeleteFaculty)

	//for Marks
	r.POST("/marks", handlers.CreateMarks)
	r.GET("/marks", handlers.GetMarks)
	r.PUT("/marks", handlers.UpdateMarks)
	r.DELETE("/marks/:id", handlers.DeleteMarks)

	//for fees
		r.POST("/fees", handlers.CreateFees)
		r.GET("/fees", handlers.GetAllFees) 
}
