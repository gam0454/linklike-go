// Package handler wires the HTTP routes (the Java controller package).
// Each API group registers its own routes in its own file (account.go,
// archive.go, ...); New only assembles them.
package handler

import (
	"net/http"
	"sync/atomic"

	"link-like-lovelive/internal/gamedata"
	"link-like-lovelive/internal/service"
	"link-like-lovelive/internal/userdata"
)

// New builds the router with every endpoint of the Java application.
// store is the read-only game data; users is the per-player storage;
// japanese, when on, sends the activity record texts in Japanese.
func New(store *gamedata.Store, users userdata.Store, japanese *atomic.Bool) http.Handler {
	sessions := service.NewSessionService(store, users)
	fan := service.NewFanLevelService(store, users)
	profiles := service.NewProfileService(store, users, fan)
	mux := http.NewServeMux()

	registerAccount(mux, store, users)
	registerActivityRecord(mux, store, users, japanese)
	registerAnnounce(mux)
	withstations := service.NewWithstationService(store, users, fan)
	registerArchive(mux, store, withstations)
	registerBoxEvent(mux, store, users)
	registerCard(mux, store, users, fan)
	registerItem(mux, store, users)
	registerMission(mux, store, users)
	registerOutQuestLive(mux, store, users, fan)
	registerChapter(mux, store, users)
	registerCircle(mux, store, users, profiles)
	registerCollection(mux, store, users)
	registerFollow(mux, store, users, profiles)
	registerFriend(mux, users, profiles)
	registerGacha(mux, store, users)
	registerExchange(mux, store, users)
	registerShop(mux, store, users)
	registerHome(mux, store, users, profiles)
	registerPresentBox(mux, store, users)
	registerProfile(mux, profiles)
	registerRegister(mux, sessions, users)
	registerRhythmGame(mux, store, users, fan)
	registerTutorial(mux, users)
	registerUser(mux, store, sessions, users)
	registerWebview(mux, store, users)
	registerWithlive(mux)
	registerFeslive(mux)
	registerWithstation(mux, withstations)

	return withUser(sessions, withJSONErrors(mux))
}
