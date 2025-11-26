## Overview
A beginner-friendly Go project that fetches random jokes from the Chuck Norris API using generative AI prompts. This toolkit demonstrates basic Go syntax, HTTP requests and JSON decoding.

## Requirements
- Go installed ([https://golang.org/dl/](https://golang.org/dl/))
- Optional: Postman for testing the API
- Optional: Flask To demonstrate Fexibility of uisng Different Frameworks

GO-JOKES-TOOLKIT/
├── main.go                  # Go code to fetch and display jokes
├── README.md                # Project instructions
├── Images/                  # Screenshots of terminal, Postman, and Flask version
│   ├── 1.png
│   ├── Jokes-Toolkit.png
│   └── jokes-code.png
├── Flask-Version/           # Bonus Flask comparison version
│   └── app.py
└── Beginner_Toolkit_Go_Jokes.pdf  # Optional documentation PDF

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

    Common Issues & Fixes

Go not recognized: Add Go to system PATH.

Syntax errors: Ensure proper brackets, semicolons, and struct formatting.

Flask name errors: Use _name_ or simple string "" in Flask constructor.

Postman not required: API tested via Go code or Flask app directly.


Helpful resources:

Go Official Docs

Flask Official Docs

Stack Overflow


Bonus: Flask Version Comparison

To explore another technology, a Flask version of the jokes API was created.

Setup & Run Flask Version:

1. Navigate to the folder:



cd Flask-Version

2. Install Flask if needed:



python -m pip install flask

3. Run the app:



python app.py

4. Open browser → http://127.0.0.1:5000



Output:

Hello World! This is the Flask version of my jokes API.

Screenshots:

Terminal running Flask app

Browser showing Flask jokes message


Notes:

Demonstrates flexibility of different frameworks.

Go remains the primary toolkit for this project.


