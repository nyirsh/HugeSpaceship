package game_api

import (
	"github.com/HugeSpaceship/HugeSpaceship/internal/config"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/auth"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/comments"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/match"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/moderation"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/photos"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/resources"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/reviews"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/settings"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/slots"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/controllers/users"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/api/game_api/middlewares"
	"github.com/HugeSpaceship/HugeSpaceship/internal/http/middleware"
	"github.com/HugeSpaceship/HugeSpaceship/internal/model/lbp_xml/slot"
	resMan "github.com/HugeSpaceship/HugeSpaceship/internal/resources"
	"github.com/HugeSpaceship/HugeSpaceship/internal/textfilter"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ResourceBootstrap(group chi.Router, res *resMan.ResourceManager, pool *pgxpool.Pool) {

	group.With(middleware.DBCtxMiddleware(pool), middlewares.TicketAuthMiddleware).Get("/r/{hash}", resources.GetResourceHandler(res))
}

func APIBootstrap(r chi.Router, cfg *config.Config, res *resMan.ResourceManager, pool *pgxpool.Pool, filter *textfilter.Live, announcement *utils.Live[string]) {
	r.Use(middlewares.PSPVersionMiddleware(cfg), middlewares.ServerHeaderMiddleware)

	slot.LevelFeatures.Comments = cfg.GameAPI.LevelCommentsEnabled
	slot.LevelFeatures.Reviews = cfg.GameAPI.LevelReviewsEnabled

	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.NoCache)

	r.With(middleware.DBCtxMiddleware(pool)).Post("/login", auth.LoginHandler(cfg))
	r.Get("/eula", controllers.EulaHandler())

	// LittleBigPlanet compatible GameAPI, required NpTicket auth
	authGameAPI := r.With(middleware.DBCtxMiddleware(pool), middlewares.TicketAuthMiddleware)
	authGameAPI.With(middleware.DBCtxMiddleware(pool)).Get("/announce", controllers.AnnounceHandler(announcement))
	authGameAPI.Get("/network_settings.nws", settings.NetSettingsHandler(cfg))

	// LittleBigPlanet compatible GameAPI with digest calculation
	digestRequiredAPI := authGameAPI.With(middlewares.DigestMiddleware(cfg))
	digestRequiredAPI.Post("/match", match.MatchmakingEndpoint())                     // Matchmaking room management
	digestRequiredAPI.Post("/upload/{hash}", resources.UploadResources(res))          // resource uploading
	digestRequiredAPI.Get("/totalPlayerCount", controllers.TotalPlayerCountHandler()) // plain text
	digestRequiredAPI.Post("/update_my_pins", users.UpdatePinsHandler())              // JSON
	digestRequiredAPI.Get("/get_my_pins", users.GetPinsHandler())                     // JSON
	digestRequiredAPI.Post("/reset_pin_progress", users.ResetPinsHandler())

	// GameAPI with automatic content type
	xmlAPI := digestRequiredAPI.With(render.SetContentType(render.ContentTypeXML))
	xmlAPI.Get("/user/{username}", users.UserGetHandler())
	xmlAPI.Get("/users", users.UsersGetHandler())
	xmlAPI.Get("/userList", users.UserListGetHandler()) // the Vita's lookup of its PSN friends
	xmlAPI.Get("/myFriends", users.MyFriendsHandler())

	xmlAPI.Get("/privacySettings", settings.GetPrivacySettingsHandler())
	xmlAPI.Post("/privacySettings", settings.SetPrivacySettingsHandler())
	xmlAPI.Get("/t_conf", controllers.TelemetryConfigHandler())

	xmlAPI.Post("/npdata", settings.NpDataEndpoint())
	xmlAPI.Get("/notification", controllers.NotificationController())
	xmlAPI.Post("/goodbye", auth.LogoutHandler())
	xmlAPI.Get("/news", controllers.NewsHandler())
	xmlAPI.Get("/news/{id}", controllers.LBP2NewsHandler())
	xmlAPI.Get("/stream", slots.StreamHandler())
	xmlAPI.Get("/stream/user2/{username}", slots.PlayerStreamHandler())

	xmlAPI.Get("/slots", slots.GetSlotsHandler())
	xmlAPI.Get("/slots/by", slots.GetSlotsByHandler())
	xmlAPI.Get("/slots/search", slots.SearchSlotsHandler())
	xmlAPI.Get("/slotList", slots.SlotListHandler()) // levels by ID
	xmlAPI.Get("/slots/lbp2luckydip", slots.LuckyDipHandler())
	xmlAPI.Get("/slots/thumbs", slots.HighestRatedLevelsHandler())
	xmlAPI.Get("/slots/lbp2cool", slots.HighestRatedLevelsHandler())
	xmlAPI.Get("/slots/cool", slots.HighestRatedLevelsHandler())
	xmlAPI.Get("/slots/highestRated", slots.HighestRatedLevelsHandler())
	xmlAPI.Get("/slots/mostHearted", slots.MostHeartedLevelsHandler())
	xmlAPI.Get("/slots/mostUniquePlays", slots.MostUniquePlaysLevelsHandler())

	xmlAPI.Get("/slots/developer", slots.GetDeveloperSlotsHandler())
	xmlAPI.Get("/slots/mmpicks", controllers.EmptyListHandler("slots")) // no team picks yet
	xmlAPI.Get("/planetStats", controllers.PlanetStatsHandler())

	xmlAPI.Get("/s/user/{id}", slots.GetSlotHandler())
	xmlAPI.Get("/s/developer/{id}", slots.GetDeveloperSlotHandler())
	xmlAPI.Post("/play/{slotType}/{id}", slots.PlaySlotHandler())

	xmlAPI.Post("/scoreboard/{slotType}/{id}", slots.UploadScoreHandler())
	xmlAPI.Get("/topscores/{slotType}/{id}/{type}", slots.TopScoresHandler())
	xmlAPI.Get("/friendscores/{slotType}/{id}/{type}", slots.FriendScoresHandler())
	// The Vita posts nearscores with the players to rank around in the body
	xmlAPI.Get("/nearscores/{slotType}/{id}/{type}", slots.NearScoresHandler())
	xmlAPI.Post("/nearscores/{slotType}/{id}/{type}", slots.NearScoresHandler())
	// The Vita puts the challenge's ID before the type
	xmlAPI.Get("/topchallengescores/{slotType}/{id}/{type}", slots.ChallengeScoresHandler())
	xmlAPI.Get("/topchallengescores/{slotType}/{id}/{challengeId}/{type}", slots.ChallengeScoresHandler())
	xmlAPI.Post("/dpadrate/user/{id}", slots.DPadRateHandler())

	// Hearts and the play-later queue (lolcatftw)
	xmlAPI.Post("/favourite/slot/{slotType}/{id}", slots.HeartSlotHandler())
	xmlAPI.Post("/unfavourite/slot/{slotType}/{id}", slots.UnheartSlotHandler())
	xmlAPI.Post("/favourite/user/{username}", users.HeartUserHandler())
	xmlAPI.Post("/unfavourite/user/{username}", users.UnheartUserHandler())
	xmlAPI.Post("/lolcatftw/add/{slotType}/{id}", slots.QueueSlotHandler())
	xmlAPI.Post("/lolcatftw/remove/{slotType}/{id}", slots.UnqueueSlotHandler())
	xmlAPI.Post("/lolcatftw/clear", slots.ClearQueueHandler())
	xmlAPI.Get("/favouriteSlots/{username}", slots.HeartedSlotsHandler())
	xmlAPI.Get("/favouriteUsers/{username}", users.HeartedUsersHandler())

	xmlAPI.Post("/startPublish", slots.StartPublishHandler(res))
	xmlAPI.Post("/publish", slots.PublishHandler())
	xmlAPI.Post("/unpublish/{id}", slots.UnPublishHandler())
	xmlAPI.Post("/updateUser", users.UpdateUserHandler())

	// Comments on profiles and levels
	xmlAPI.Get("/userComments/{username}", comments.UserCommentsHandler())
	xmlAPI.Post("/postUserComment/{username}", comments.PostUserCommentHandler())
	xmlAPI.Post("/deleteUserComment/{username}", comments.DeleteUserCommentHandler())
	xmlAPI.Post("/rateUserComment/{username}", comments.RateUserCommentHandler())
	xmlAPI.Get("/comments/{slotType}/{id}", comments.LevelCommentsHandler())
	xmlAPI.Post("/postComment/{slotType}/{id}", comments.PostLevelCommentHandler())
	xmlAPI.Post("/deleteComment/{slotType}/{id}", comments.DeleteLevelCommentHandler())
	xmlAPI.Post("/rateComment/{slotType}/{id}", comments.RateLevelCommentHandler())

	xmlAPI.Post("/showModerated", moderation.ShowModeratedHandler())
	xmlAPI.Post("/filter", moderation.FilterHandler(filter))

	// Photo
	xmlAPI.Post("/uploadPhoto", photos.UploadPhoto())
	xmlAPI.Post("/deletePhoto/{id}", photos.DeletePhotoHandler())
	xmlAPI.Get("/photos/by", photos.GetPhotosByHandler())
	xmlAPI.Get("/photos/with", photos.GetPhotosWithHandler())
	xmlAPI.Get("/photos/{slotType}/{id}", photos.GetSlotPhotosHandler())

	// Resource management/moderation
	xmlAPI.Post("/showNotUploaded", resources.ShowNotUploadedHandler(res))
	xmlAPI.Post("/filterResources", resources.ShowNotUploadedHandler(res))

	// FIXME: Stubbed APIs
	// These need to be implemented at some point
	xmlAPI.Get("/promotions", controllers.StubEndpoint())
	xmlAPI.Get("/user/{username}/playlists", controllers.StubEndpoint())
	xmlAPI.Get("/farc_hashes", controllers.StubEndpoint())

	xmlAPI.Get("/slots/lolcatftw/{username}", slots.QueuedSlotsHandler())
	xmlAPI.Get("/slots/busiest", slots.BusiestLevelsHandler()) // levels players are in right now
	xmlAPI.Get("/slots/tag", slots.TaggedLevelsHandler())
	xmlAPI.Get("/slots/like/{slotType}/{id}", slots.LikeLevelsHandler())

	// Lists the server doesn't keep yet: always empty
	xmlAPI.Get("/reviewsBy/{username}", reviews.ReviewsByHandler())
	xmlAPI.Get("/reviewsFor/{slotType}/{id}", reviews.ReviewsForHandler())
	xmlAPI.Post("/postReview/{slotType}/{id}", reviews.PostReviewHandler())
	xmlAPI.Post("/rateReview/{slotType}/{id}/{username}", reviews.RateReviewHandler())
	xmlAPI.Post("/deleteReview/{slotType}/{id}/{username}", reviews.DeleteReviewHandler())

}
