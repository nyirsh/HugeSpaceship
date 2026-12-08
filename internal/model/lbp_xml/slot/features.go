package slot

// LevelFeatures is whether levels take comments and reviews, which every level shows as
// commentsEnabled and reviewsEnabled. Games don't let a level's creator choose when publishing, so
// the server's config decides, when the game API starts.
var LevelFeatures = struct{ Comments, Reviews bool }{Comments: true, Reviews: true}
