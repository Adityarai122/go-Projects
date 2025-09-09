package handlers

import "net/http"

func CreateTeacher(w http.ResponseWriter,r * http.Request){
	w.Write([]byte("Teacher fetched name aditya"))
}
func GetTeacher(w http.ResponseWriter,r * http.Request){
	w.Write([]byte("Teacher fetched name aditya"))
}