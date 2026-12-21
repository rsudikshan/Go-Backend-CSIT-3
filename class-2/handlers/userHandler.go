package handlers

import (
	// "encoding/json"
	"encoding/json"
	"net/http"
)

type UserHandler interface {
	CreateUser(res http.ResponseWriter, req *http.Request)
	DeleteUser(res http.ResponseWriter, req *http.Request)
	UpdateUser(res http.ResponseWriter, req *http.Request)
	GetUser(res http.ResponseWriter, req *http.Request)
	GetUsers(res http.ResponseWriter, req *http.Request)
}

type userHandler struct {
}

func (uh *userHandler) CreateUser(res http.ResponseWriter, req *http.Request)  {
	if req.Method != http.MethodPost{
		http.Error(res, "invalid request method", http.StatusBadRequest)
		return
	}

	if err:=req.ParseForm(); err!=nil {
		http.Error(res, "invalid form", http.StatusBadRequest)
		return
	}
	// encoder := json.NewDecoder(req.Body)
	// encoder.
}

func (uh *userHandler) UpdateUser(res http.ResponseWriter, req *http.Request){

}

func (uh *userHandler) DeleteUser(res http.ResponseWriter, req *http.Request){

}

func (uh *userHandler) GetUser(res http.ResponseWriter, req *http.Request){
	jsonEncoder := json.NewEncoder(res)
	//res.Header().Set("Content-Type","application/json")
	res.WriteHeader(http.StatusOK)
	jsonEncoder.Encode("hello")
}

func (uh *userHandler) GetUsers(res http.ResponseWriter, req *http.Request){

}

func NewUserHandler() UserHandler {
	return &userHandler{

	}
}