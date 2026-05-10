package server

import (
	"net/http"
)

func Routes() *http.ServeMux {
	mux := http.NewServeMux()
	// mux.HandleFunc("/test", Test)
	return mux
}

// func Test(w http.ResponseWriter, r *http.Request) {
// 	fmt.Println("This is a test")
// }
