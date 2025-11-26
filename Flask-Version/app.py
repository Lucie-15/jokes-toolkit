from flask import Flask

app = Flask("")

@app.route("/")
def hello():
    return "Hello World! This is the Flask version of my jokes API."

app.run(debug=True, host="0.0.0.0", port=5000)