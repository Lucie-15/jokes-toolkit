package main

import (
	// 	For Decoding JSON reesponses from the API
	"encoding/json"
	// For Printing output to the terminal
	"fmt"
	//For Making HTTP requests
	"net/http"
)

// Joke struct defines the structure of the JSON response we expect
type Joke struct {
	Value string `json:"value"` // Maps the "value" field from JSON to this variable
}

func main() {
	//Make a request to the chuck Norris jokes API
	resp, err := http.Get("https://api.chucknorris.io/jokes/random")
	if err != nil {
		//Check if there was an error making the request
		fmt.Println("Error:", err) //Print the error
		return                     // Stop the execution if the request Fails
	}
	defer resp.Body.Close() //Ensure the response body is Closed after we're done

	var joke Joke // Create a variable to store the decoded JSON response into our joke struct
	json.NewDecoder(resp.Body).Decode(&joke)
	//Print the random joke to the terminal
	fmt.Println("Random Joke:", joke.Value)
}
