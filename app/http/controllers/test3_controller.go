package controllers

import (
	"github.com/goravel/framework/contracts/http"
)

type Test3Controller struct {
	// Dependent services
}

func NewTest3Controller() *Test3Controller {
	return &Test3Controller{
		// Inject services
	}
}

func (r *Test3Controller) Index(ctx http.Context) http.Response {
	return nil
}	
