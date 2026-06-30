package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func greet(w http.ResponseWriter, r *http.Request) {
	fmt.Println("helloo vikas")
}

func CreateEmployee(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var emp Employee
	json.NewDecoder(r.Body).Decode(&emp) // // data json ke format me le rhe

	Database.Create(&emp)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(emp) //    json ke format me vapis bhej rhe
}

func GetEmployees(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	var emp []Employee
	Database.Find(&emp)
	json.NewEncoder(w).Encode(emp)

}

func GetEmployeeById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	var emp Employee
	Database.First(&emp,mux.Vars(r)["eid"])// get id by ,mux.vars
	json.NewEncoder(w).Encode(emp)

}

func UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	var emp Employee

	Database.First(&emp,mux.Vars(r)["eid"])// find emplpyee by id 

	json.NewDecoder(r.Body).Decode(&emp)
	Database.Save(&emp)
	json.NewEncoder(w).Encode(emp)

}

func DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	var emp Employee

	Database.Delete(&emp,mux.Vars(r)["eid"])

	
	
	json.NewEncoder(w).Encode("Employee Detail Succesfully")

}

