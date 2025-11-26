## Overview
A beginner-friendly Go project that fetches random jokes from the Chuck Norris API using generative AI prompts. This toolkit demonstrates basic Go syntax, HTTP requests and JSON decoding.

## Requirements
- Go installed ([https://golang.org/dl/](https://golang.org/dl/))
- Optional: Postman for testing the API

## Project Structure
├── main.go          # Go code to fetch and display jokes
├── README.md        # Project instructions
├── screenshots/     # Optional: terminal & Postman screenshots
└── Beginner_Toolkit_Go_Jokes.pdf  # Optional: documentation PDF

 ## Setup & Run
1. *Open your terminal (PowerShell or VS Code terminal)*  
2. Navigate to your project folder:
```bash
cd C:\Users\ADMIN\Desktop\GO-JOKES-TOOLKIT
3. Run the Go program:
go run main.go
4. You’ll see random jokes printed in your terminal.

Testing API in Postman

Method: GET

URL: https://api.chucknorris.io/jokes/random

Body: leave blank

Click Send → See JSON response
