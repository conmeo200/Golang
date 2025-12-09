package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type User struct{
	ID string `json:"id"`
	Name string `json:"name"`
	Age int16 `json:"age"`
}

func findFirstUserByID(id string) (*User, error) {
	users := initUser()

	if len(users) == 0 {
		return nil, fmt.Errorf("user list is empty")
	}

	for _, value := range users {
		if value.ID == id {
			return &value, nil
		}
	}

	return nil, fmt.Errorf("user not found")
}

func delUserByID(id string) ([]User, error) {
	users := initUser()
	var result []User

	if len(users) == 0 {
		return nil, fmt.Errorf("user 	list is empty")
	}

	for _, value := range users {
		if value.ID != id {
			result = append(result, value)
		}
	}

	return result, nil
}

func initUser() []User{
	return []User{
		{ID: "1", Name: "Nguuyen Van A", Age: 12},
		{ID: "2", Name: "Nguuyen Van b", Age: 16},
	}
}

func (u *User) listUser() []User{
	return initUser()
}

func detailUser(id string) (*User, error) {
	user, error := findFirstUserByID(id)

	return user, error
}


func createUser(id string, name string, age int16) ([]User, error){
	if id == "" && name == "" && age == 0 {
		return nil, fmt.Errorf("Data Invalid")
	}

	newUser      := User{}
	newUser.ID    = id
	newUser.Name  = name
	newUser.Age   = age

	listUsers := append(initUser(), newUser)
	log.Println(newUser, listUsers)
	
	return listUsers, nil
}

func getUsersHandle(w http.ResponseWriter, r *http.Request) {
	user := User{}
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(user.listUser())
	log.Printf("Request %s", r.URL)
}

func detailUserHandle(w http.ResponseWriter, r *http.Request) {
	id     		:= r.URL.Path[len("/user/"):]
	user, error := detailUser(id)

	if error != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(user)
	log.Printf("Request %s", r.URL)

}

func createlUserHandle(w http.ResponseWriter, r *http.Request) {
	user, error := createUser("3", "Nguyen van c", 15)

	if error != nil {
		json.NewEncoder(w).Encode(map[string]string{"status": "400", "messages": "Del User Error" + error.Error()})
		return
	}

	log.Println(user)
	json.NewEncoder(w).Encode(user)
}

func delUserHandle(w http.ResponseWriter, r *http.Request) {
	id     			 := r.URL.Path[len("/user/del/"):]
	listUsers, error := delUserByID(id)

	if error != nil {
		json.NewEncoder(w).Encode(map[string]string{"status": "400", "messages": "Del User Error, Msg : " + error.Error()})
		return
	}

	log.Println(listUsers)
	json.NewEncoder(w).Encode(listUsers)
}

func greetHandle(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	if name == "" {
		name = "Guest"
	}

	fmt.Fprintf(w, "hello %s", name)
	log.Printf("Request %s", r.URL)
}

func main(){

	//http.HandleFunc("/", helloHanlde)
	http.HandleFunc("/users", getUsersHandle)
	http.HandleFunc("/user/", detailUserHandle)
	http.HandleFunc("/user/add", createlUserHandle)
	http.HandleFunc("/user/del/", delUserHandle)

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}