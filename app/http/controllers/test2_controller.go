package controllers

import (
	"github.com/goravel/framework/contracts/http"
)

type Test2Controller struct {
	// Dependent services
}

func NewTest2Controller() *Test2Controller {
	return &Test2Controller{
		// Inject services
	}
}

func (r *Test2Controller) Index(ctx http.Context) http.Response {
	return nil
}	
