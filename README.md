# Fullstack blog with go backend api and react frontend

This project is combining simple basic examples into a basic full-stack application

## Use docker compose up to start containers

In the project directory, you can run:

### `docker compose up`

This will start a go and a node.js container service. 
Project root is mounted into both containers on /app for development.

run
```
go run .
```
inside the go container, this will start the backenapi on localhost:8080


run
```
npm intsall && npm start
```
inside the node container, this will start the react frontend app on localhost:3000


Open [http://localhost:3000](http://localhost:3000) to view it in your browser.


The react frontend does fetch data from the go backend api.