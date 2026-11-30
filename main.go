package main

import (
	"fmt"
	"net/http"
	"strconv"
)

type User struct {
	ID       int
	Name     string
	Nickname string
	Email    string
	Age      int
}

var users = make(map[int]User)
var nextID = 1

func MainRoute(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "<h1>Hello this is User App</h1>")
	fmt.Fprintln(w, `<button type="button" onclick="location.href='/CreateUser'">Create User</button>`)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	switch r.Method {
	case http.MethodPost:
		name := r.FormValue("username")
		nickname := r.FormValue("usernickname")
		email := r.FormValue("useremail")
		ageStr := r.FormValue("userage")

		age, err := strconv.Atoi(ageStr)
		if err != nil {
			http.Error(w, "Age must be a number", http.StatusBadRequest)
			return
		}

		u := User{ID: nextID, Name: name, Nickname: nickname, Email: email, Age: age}
		users[nextID] = u
		nextID++

		// после создания отправляем на страницу со списком
		http.Redirect(w, r, "/Users", http.StatusSeeOther)

	default: // GET — показываем форму
		fmt.Fprintln(w, `<form method="POST" action="/CreateUser">
			<input type="text" placeholder="Enter your Name:" name="username"/>
			<input type="text" placeholder="Enter your Nickname:" name="usernickname"/>
			<input type="email" placeholder="Enter your Email:" name="useremail"/>
			<input type="number" placeholder="Enter your age:" name="userage"/>
			<button type="submit">Send</button>
		</form>`)
	}
}

func getAllUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	fmt.Fprintln(w, "<h1>Все пользователи:</h1><ul>")
	for id, user := range users {
		fmt.Fprintf(w, "<li>ID: %d, Name: %s, Nickname: %s, Email: %s, Age: %d</li>",
			id, user.Name, user.Nickname, user.Email, user.Age)
	}
	fmt.Fprintln(w, "</ul>")
	fmt.Fprintln(w, `<button type="button" onclick="location.href='/CreateUser'">Go back</button>`)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", MainRoute)
	mux.HandleFunc("/CreateUser", CreateUser) // обрабатывает и GET, и POST
	mux.HandleFunc("/Users", getAllUsers)

	fmt.Println("Your server is running on http://localhost:8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
