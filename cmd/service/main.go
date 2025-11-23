package main

import (
	"log"
	"net/http"
	"pr-manager/internal/config"
	"pr-manager/internal/handlers"
	"pr-manager/internal/service/postgres"
)

func main() {
	// to set config
	cfg := config.MustLoad()

	// DataBase init
	connection, err := postgres.NewConnection("postgres", cfg.DataBasePath())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v\n", err)
	}

	mux := http.NewServeMux()

	// Pull Request handlers
	mux.HandleFunc("/pr/create", handlers.CreatePullRequest(connection))
	mux.HandleFunc("/pr/update", handlers.UpdatePullRequest(connection))
	mux.HandleFunc("/pr/delete", handlers.DeletePullRequest(connection))
	mux.HandleFunc("/pr/list", handlers.GetPullRequests(connection))
	mux.HandleFunc("/pr/get", handlers.GetPullRequest(connection))
	mux.HandleFunc("/pr/reviewer/add", handlers.AddReviewerToPR(connection))
	mux.HandleFunc("/pr/reviewer/remove", handlers.RemoveReviewerFromPR(connection))
	mux.HandleFunc("/pr/reviewer/reassign", handlers.ReassignReviewer(connection))

	// Team handlers
	mux.HandleFunc("/team/create", handlers.CreateTeam(connection))
	mux.HandleFunc("/team/update", handlers.UpdateTeam(connection))
	mux.HandleFunc("/team/delete", handlers.DeleteTeam(connection))
	mux.HandleFunc("/team/list", handlers.GetTeams(connection))
	mux.HandleFunc("/team/get", handlers.GetTeam(connection))
	mux.HandleFunc("/team/user/add", handlers.AddUserToTeam(connection))
	mux.HandleFunc("/team/user/remove", handlers.RemoveUserFromTeam(connection))

	// User handlers
	mux.HandleFunc("/user/create", handlers.CreateUser(connection))
	mux.HandleFunc("/user/update", handlers.UpdateUser(connection))
	mux.HandleFunc("/user/delete", handlers.DeleteUser(connection))
	mux.HandleFunc("/user/list", handlers.GetUsers(connection))
	mux.HandleFunc("/user/get", handlers.GetUser(connection))

	if err = http.ListenAndServe(cfg.HTTPServer.Address, mux); err != nil {
		log.Fatalf("Failed to start server: %v\n", err)
	}
}
