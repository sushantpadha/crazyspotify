package models

import "encoding/json"

type HealthResponse struct {
	PlaybackReady bool `json:"playback_ready"`
}

type VolumeResponse struct {
	Value int `json:"value"`
	Max   int `json:"max"`
}

type ResolvedTrack struct {
	URI        string            `json:"uri"`
	UID        string            `json:"uid"`
	Name       string            `json:"name"`
	Artists    []string          `json:"artists"`
	Img        string            `json:"img"`
	AlbumName  string            `json:"album_name"`
	DurationMs int               `json:"duration_ms"`
	AlbumURI   string            `json:"album_uri"`
	ArtistURI  string            `json:"artist_uri"`
	Metadata   map[string]string `json:"metadata"`
}

type ResolveTracksResponse struct {
	URI     string          `json:"uri"`
	Offset  int             `json:"offset"`
	Limit   int             `json:"limit"`
	Total   int             `json:"total"`
	HasNext bool            `json:"has_next"`
	Tracks  []ResolvedTrack `json:"tracks"`
}

type EventType string

const (
	// EventTypeWillPlay precedes every metadata event. The librespot package
	// consumes it; it never reaches the app.
	EventTypeWillPlay EventType = "will_play"
	EventTypeMetadata EventType = "metadata"
	EventTypePlaying  EventType = "playing"
	EventTypePaused   EventType = "paused"
	EventTypeStopped  EventType = "stopped"
	EventTypeSeek     EventType = "seek"
	EventTypeVolume   EventType = "volume"

	EventTypeRepeatContext EventType = "repeat_context"
	EventTypeRepeatTrack   EventType = "repeat_track"

	// EventTypePlaybackError says a song failed to load or play; see
	// PlaybackErrorEventData.
	EventTypePlaybackError EventType = "playback_error"

	// EventTypeActive says playback is here: Spotify transferred it to the
	// daemon. The daemon sends none for a play request through its API.
	// EventTypeInactive says it went to another device (or was stopped through
	// the API). Neither has a payload.
	EventTypeActive   EventType = "active"
	EventTypeInactive EventType = "inactive"

	// EventTypeDisconnected and EventTypeReconnected are made by the app, not
	// the daemon: the event socket dropped, and it is back.
	EventTypeDisconnected EventType = "disconnected"
	EventTypeReconnected  EventType = "reconnected"
)

type EventEnvelope struct {
	Type EventType       `json:"type"`
	Data json.RawMessage `json:"data"`
}

type WillPlayEventData struct {
	ContextURI string `json:"context_uri"`
	URI        string `json:"uri"`
	PlayOrigin string `json:"play_origin"`
}

type MetadataEventData struct {
	// ContextURI is not sent by the daemon: the librespot package fills it from
	// the events around it.
	ContextURI    string   `json:"context_uri"`
	URI           string   `json:"uri"`
	Name          string   `json:"name"`
	ArtistNames   []string `json:"artist_names"`
	AlbumName     string   `json:"album_name"`
	AlbumCoverURL *string  `json:"album_cover_url"`
	Position      int      `json:"position"`
	Duration      int      `json:"duration"`
}

type PlayingEventData struct {
	ContextURI string `json:"context_uri"`
	URI        string `json:"uri"`
	Resume     bool   `json:"resume"`
	PlayOrigin string `json:"play_origin"`
}

type PausedEventData struct {
	ContextURI string `json:"context_uri"`
	URI        string `json:"uri"`
	PlayOrigin string `json:"play_origin"`
}

type StoppedEventData struct {
	PlayOrigin string `json:"play_origin"`
}

type SeekEventData struct {
	ContextURI string `json:"context_uri"`
	URI        string `json:"uri"`
	Position   int    `json:"position"`
	Duration   int    `json:"duration"`
	PlayOrigin string `json:"play_origin"`
}

type VolumeEventData struct {
	Value int `json:"value"`
	Max   int `json:"max"`
}

type PlayerEvent struct {
	Type     EventType
	WillPlay *WillPlayEventData
	Metadata *MetadataEventData
	Playing  *PlayingEventData
	Paused   *PausedEventData
	Stopped  *StoppedEventData
	Seek     *SeekEventData
	Volume   *VolumeEventData
	Repeat   *RepeatEventData // repeat_context and repeat_track

	PlaybackError *PlaybackErrorEventData
}

// PlaybackErrorEventData is the payload of a playback_error event. Stage is
// load, playback, resume or session; Kind is restricted, unsupported,
// rate_limited, rejected, server, timeout, network or unknown. Message is the
// daemon's raw error text and can be a long Go error chain.
type PlaybackErrorEventData struct {
	ContextURI string `json:"context_uri"`
	URI        string `json:"uri"`
	PlayOrigin string `json:"play_origin"`
	Stage      string `json:"stage"`
	Kind       string `json:"kind"`
	Unplayable bool   `json:"unplayable"`
	Message    string `json:"message"`
}

type RepeatEventData struct {
	Value bool `json:"value"`
}

// Status is GET /status. Only the fields the app reads are modelled.
type Status struct {
	ContextURI     *string      `json:"context_uri"`
	ContextName    *string      `json:"context_name"`
	Stopped        bool         `json:"stopped"`
	Paused         bool         `json:"paused"`
	Volume         int          `json:"volume"`
	VolumeSteps    int          `json:"volume_steps"`
	RepeatContext  bool         `json:"repeat_context"`
	RepeatTrack    bool         `json:"repeat_track"`
	ShuffleContext bool         `json:"shuffle_context"`
	Track          *StatusTrack `json:"track"`
}

type StatusTrack struct {
	URI         string   `json:"uri"`
	Name        string   `json:"name"`
	ArtistNames []string `json:"artist_names"`
	AlbumName   string   `json:"album_name"`
	// AlbumCoverURL is the same field as in the metadata event.
	AlbumCoverURL *string `json:"album_cover_url"`
	Position      int     `json:"position"`
	Duration      int     `json:"duration"`
}

// Provider values of QueueTrack.
const (
	QueueProviderQueue   = "queue"   // added by the user
	QueueProviderContext = "context" // up next from the playing context
)

type QueueTrack struct {
	URI      string   `json:"uri"`
	Name     string   `json:"name"`
	Artists  []string `json:"artists"`
	Provider string   `json:"provider"`
}

// QueueResponse is GET /player/queue: user-queued items first, then context
// items, in play order. The index of a track in Tracks is what
// /player/queue/remove and /player/skip_to take.
type QueueResponse struct {
	Tracks []QueueTrack `json:"tracks"`
}

type LikedState struct {
	URI   string `json:"uri"`
	Liked bool   `json:"liked"`
}

type LikedStates struct {
	Items []LikedState `json:"items"`
}

type LibraryPlaylist struct {
	URI           string   `json:"uri"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	OwnerUsername string   `json:"owner_username"`
	Length        int      `json:"length"`
	ImageURL      *string  `json:"image_url"`
	Collaborative bool     `json:"collaborative"`
	CanEdit       bool     `json:"can_edit"`
	Folder        []string `json:"folder"`
}

type LibraryPlaylists struct {
	Total  int               `json:"total"`
	Offset int               `json:"offset"`
	Limit  int               `json:"limit"`
	Items  []LibraryPlaylist `json:"items"`
}

type PlaylistContainsState struct {
	URI       string `json:"uri"`
	Contained bool   `json:"contained"`
}

type PlaylistContains struct {
	Items []PlaylistContainsState `json:"items"`
}

// PlaylistCreated is the answer of POST /library/playlists/create.
type PlaylistCreated struct {
	URI string `json:"uri"`
}
