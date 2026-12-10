package controller

import (
	"context"
	"net/http"

	"github.com/gorilla/websocket"
)

type VoteController interface {
	Save(w http.ResponseWriter, r *http.Request)
	GetTotalVotesByCandidateId(w http.ResponseWriter, r *http.Request)
	VotesLiveResult(w http.ResponseWriter, r *http.Request)
	CheckIfUserHasVoted(w http.ResponseWriter, r *http.Request)
	ListenToDB(ctx context.Context)
	StreamVoteEvents(ctx context.Context, wsConn *websocket.Conn)
}
