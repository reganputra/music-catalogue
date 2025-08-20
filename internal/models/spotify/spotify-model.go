package spotify

type SearchResponse struct {
	Items  []SpotifyTrackObject `json:"items"`
	Total  int                  `json:"total"`
	Limit  int                  `json:"limit"`
	Offset int                  `json:"offset"`
}

type SpotifyTrackObject struct {
	AlbumType        string   `json:"albumType"`
	AlbumTotalTracks int      `json:"totalTracks"`
	AlbumImages      []string `json:"albumImagesUrl"`
	AlbumName        string   `json:"albumName"`
	ArtistsName      []string `json:"artistsName"`
	Explicit         bool     `json:"explicit"`
	Id               string   `json:"id"`
	Name             string   `json:"name"`
	IsLiked          *bool    `json:"isLiked"`
}

type RecommendationsResponse struct {
	Items []SpotifyTrackObject `json:"items"`
}
