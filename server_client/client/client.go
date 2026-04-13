package main

import (
	"net/http"
)

func main() {

	resp, err := http.Post("http://localhost:8888/person")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

}
