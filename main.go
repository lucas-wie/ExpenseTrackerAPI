package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"strconv"
	"fmt"
	"slices"
)

type expense struct { 
	// tags `json:field`` specifies what a field's name should be when the struct's content are serialized to JSON
	ID 			int  	`json:id`
	Description string  `json:description`
	Value 		float64 `json:value`
}

var expenses = []expense{
	{ ID: 1, Description: "Livro O Código da Vinci", Value: 49.90 },
	{ ID: 2, Description: "Mangá 20th Century Boys Volume 1", Value: 52.70 },
	{ ID: 3, Description: "Mr Mercedes", Value: 79.90 },
}

func getExpenses(context *gin.Context) {
	context.IndentedJSON(http.StatusOK, expenses)
}

func postExpense(context *gin.Context) {
	var newExpense expense

	// Call BindJSON to bind the received JSON to newExpense
	// Context.BindJSON binds the request body to newAlbum.
	// BindJSON this method use MustBindWith under the hood. If there is a binding error, the request is aborted with c.AbortWithError(400, err).SetType(ErrorTypeBind).
	if err := context.BindJSON(&newExpense); err != nil {
		return
	} 

	// Add the new album to the slice.
	expenses = append(expenses, newExpense)
	context.IndentedJSON(http.StatusCreated, newExpense)
}

func getExpenseByID(context *gin.Context) {
	id, error := strconv.Atoi(context.Param("id"))

	if error != nil {
		fmt.Println("Error converting string to integer:", error)
		return
	}

	position := findExpensePositionByID(id)
	if position < 0 {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": "expense not found"})
	}
	
	context.IndentedJSON(http.StatusOK, expenses[position])
}

func putExpense(context *gin.Context) {
	var updatedExpense expense

	if error := context.BindJSON(&updatedExpense); error != nil {
		return
	}
	
	position := findExpensePositionByID(updatedExpense.ID)

	if position < 0 {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": "Expense for update not found"})
	}

	expenses[position].Description = updatedExpense.Description
	expenses[position].Value = updatedExpense.Value

	context.IndentedJSON(http.StatusOK, expenses[position])
}

func deleteExpense(context *gin.Context) {
	expenseToDeleteId, error  := strconv.Atoi(context.Param("id"))

	if error != nil {
		fmt.Println("Error converting string to integer:", error)
		return
	}

	position := findExpensePositionByID(expenseToDeleteId)

	if position < 0 {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": "Expense for update not found"})
	}

	expenses = slices.Delete(expenses, position, position+1)
	context.IndentedJSON(http.StatusOK, gin.H{"message": "Expense deleted"})
}

func findExpensePositionByID(id int) int {
	for _, expense := range expenses {
		if expense.ID == id {
			return expense.ID - 1
		}
	}
	return -1
}

func main() {
	router := gin.Default() // 
	router.GET("/expenses", getExpenses)
	router.GET("/expenses/:id", getExpenseByID)
	router.POST("/expenses", postExpense)
	router.PUT("/expenses/update", putExpense)
	router.DELETE("/expenses/delete/:id", deleteExpense)

	router.Run("localhost:8080")
}