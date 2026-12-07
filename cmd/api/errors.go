package main

import (
	"log"
	"net/http"
)

func (app *application) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("Internal server error:%s path: %s err:%s", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusInternalServerError, "Internal Server error")
}

func (app *application) badRequest(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("Status bad req error:%s path: %s err:%s", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusBadRequest, "Bad Request")
}

func (app *application) notFound(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("Not Found error:%s path: %s err:%s", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusNotFound, "Not Found")
}

func (app *application) conflict(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("Status Confict :%s path:%s err:%s", r.Method, r.URL.Path, err)

	writeJSON(w, http.StatusConflict, "Resource Already Exists")
}
