package librespot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"time"

	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

const (
	healthPath        = "/"
	playPath          = "/player/play"
	playpausePath     = "/player/playpause"
	seekPath          = "/player/seek"
	nextPath          = "/player/next"
	previousPath      = "/player/prev"
	volumePath        = "/player/volume"
	resolveTracksPath = "/resolver/tracks"
	shufflePath       = "/player/shuffle_context"
)

// TransportTimeout bounds one transport call (play/pause, seek, next, previous,
// volume, shuffle). Those calls are not retried. Tests shorten it.
var TransportTimeout = 5 * time.Second

type LibrespotApiServer struct {
	url string
}

type LibrespotApiClient struct {
	server *LibrespotApiServer
	client *http.Client
}

func NewLibrespotApiServer(host string, port int) *LibrespotApiServer {
	return &LibrespotApiServer{url: fmt.Sprintf("http://%s:%d", host, port)}
}

func (l *LibrespotApiServer) GetServerUrl() string {
	return l.url
}

func NewLibrespotApiClient(server *LibrespotApiServer) *LibrespotApiClient {
	cfg := utils.GetConfig().Librespot
	client := http.Client{
		Timeout: time.Duration(cfg.Timeout) * time.Second,
	}
	return &LibrespotApiClient{
		client: &client,
		server: server,
	}
}

func (l *LibrespotApiClient) GetHealth() (*models.HealthResponse, error) {
	return l.GetHealthContext(context.Background())
}

func (l *LibrespotApiClient) GetHealthContext(ctx context.Context) (*models.HealthResponse, error) {
	url := l.server.GetServerUrl() + healthPath
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	logger.Log.Debug().Str("url", url).Msg("requesting health")
	if err != nil {
		return nil, err
	}
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("daemon health returned HTTP %d", resp.StatusCode)
	}
	resData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	healthRes, err := models.DecodeHealthResponse(resData)
	if err != nil {
		return nil, err
	}
	return &healthRes, nil
}

func (l *LibrespotApiClient) doRequest(ctx context.Context, method string, path string, body []byte) (*http.Response, error) {
	return l.doRequestRetry(ctx, method, path, body, true)
}

// doRequestRetry is doRequest; retry5xx false retries only transport errors,
// for POSTs that are not safe to repeat once the daemon answered.
func (l *LibrespotApiClient) doRequestRetry(ctx context.Context, method string, path string, body []byte, retry5xx bool) (*http.Response, error) {
	url := l.server.GetServerUrl() + path
	var requestBody io.Reader
	if body != nil {
		requestBody = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, requestBody)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	logger.Log.Debug().Msgf("requesting %+v", req)

	cfg := utils.GetConfig().Librespot
	return doWithRetry(l.client, req, cfg.MaxRetries, time.Duration(cfg.RetryDelay)*time.Millisecond, retry5xx)
}

func (l *LibrespotApiClient) doPostStatus(ctx context.Context, path string, body []byte) int {
	return l.doPost(ctx, path, body, true)
}

// StatusTimeout is what a transport call returns when the daemon did not answer in time.
const StatusTimeout = http.StatusGatewayTimeout

// doTransport POSTs a transport call once, giving up after TransportTimeout.
func (l *LibrespotApiClient) doTransport(ctx context.Context, path string, body []byte) int {
	ctx, cancel := context.WithTimeout(ctx, TransportTimeout)
	defer cancel()
	return l.doOnce(ctx, path, body)
}

// doOnce POSTs once, with no retry of any kind.
func (l *LibrespotApiClient) doOnce(ctx context.Context, path string, body []byte) int {
	resp, code := l.doOnceResponse(ctx, path, body)
	if resp == nil {
		return code
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

// doOnceResponse is doOnce for callers that need the body. On failure the
// response is nil and the code is 500, or StatusTimeout on a deadline.
func (l *LibrespotApiClient) doOnceResponse(ctx context.Context, path string, body []byte) (*http.Response, int) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.server.GetServerUrl()+path, rd)
	if err != nil {
		return nil, http.StatusInternalServerError
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := l.client.Do(req)
	if err != nil {
		logger.Log.Error().Err(err).Str("path", path).Msg("request failed")
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, StatusTimeout
		}
		return nil, http.StatusInternalServerError
	}
	return resp, resp.StatusCode
}

func (l *LibrespotApiClient) doPost(ctx context.Context, path string, body []byte, retry5xx bool) int {
	resp, err := l.doRequestRetry(ctx, http.MethodPost, path, body, retry5xx)
	if err != nil {
		logger.Log.Error().Err(err).Str("path", path).Msg("request failed")
		return http.StatusInternalServerError
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func (l *LibrespotApiClient) Play(ctx context.Context, uri string, skip_to_uri string, paused bool) int {
	playRequestJson, err := models.NewPlayRequest(uri, skip_to_uri, paused)
	if err != nil {
		logger.Log.Error().Err(err).Msg("failed to marshal play request")
		return http.StatusInternalServerError
	}

	return l.doPostStatus(ctx, playPath, playRequestJson)
}

func (l *LibrespotApiClient) PlayPause(ctx context.Context) int {
	return l.doTransport(ctx, playpausePath, nil)
}

func (l *LibrespotApiClient) Seek(ctx context.Context, position int, relative bool) int {
	seekRequestJSON, err := models.NewSeekRequest(position, relative)
	if err != nil {
		logger.Log.Error().Err(err).Msg("failed to marshal seek request")
		return http.StatusInternalServerError
	}
	return l.doTransport(ctx, seekPath, seekRequestJSON)
}

func (l *LibrespotApiClient) Next(ctx context.Context) int {
	return l.doTransport(ctx, nextPath, nil)
}

func (l *LibrespotApiClient) Previous(ctx context.Context) int {
	return l.doTransport(ctx, previousPath, nil)
}

func (l *LibrespotApiClient) SetVolume(ctx context.Context, volume int, relative bool) int {
	volumeRequestJSON, err := models.NewVolumeRequest(volume, relative)
	if err != nil {
		logger.Log.Error().Err(err).Msg("failed to marshal volume request")
		return http.StatusInternalServerError
	}

	return l.doTransport(ctx, volumePath, volumeRequestJSON)
}

func (l *LibrespotApiClient) GetVolume(ctx context.Context) (*models.VolumeResponse, error) {
	resp, err := l.doRequest(ctx, http.MethodGet, volumePath, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get volume: daemon returned status %d", resp.StatusCode)
	}

	resData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	volumeRes, err := models.DecodeVolumeResponse(resData)
	if err != nil {
		return nil, err
	}

	return &volumeRes, nil
}

func (l *LibrespotApiClient) Shuffle(ctx context.Context, shuffle bool) int {
	shuffleRequestJSON, err := models.NewShuffleRequest(shuffle)
	if err != nil {
		logger.Log.Error().Err(err).Msg("failed to marshal shuffle request")
		return http.StatusInternalServerError
	}
	return l.doTransport(ctx, shufflePath, shuffleRequestJSON)
}

func (l *LibrespotApiClient) ResolvePlaylistTracks(ctx context.Context, uri string, offset int, limit int) (*models.ResolveTracksResponse, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 10
	}

	query := url.Values{}
	query.Set("uri", uri)
	query.Set("offset", fmt.Sprintf("%d", offset))
	query.Set("limit", fmt.Sprintf("%d", limit))

	path := resolveTracksPath + "?" + query.Encode()
	resp, err := l.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to resolve playlist tracks: daemon returned status %d", resp.StatusCode)
	}

	resData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	resolved, err := models.DecodeResolveTracksResponse(resData)
	if err != nil {
		return nil, err
	}
	if uri != "" && resolved.URI == "" {
		return nil, fmt.Errorf("failed to resolve playlist tracks: daemon endpoint /resolver/tracks is not available on this binary")
	}
	logger.Log.Debug().Any("response", resolved).Msg("resolved playlist tracks")
	return &resolved, nil
}

func DoWithRetry(client *http.Client, req *http.Request, maxRetries int, retryDelay time.Duration) (*http.Response, error) {
	return doWithRetry(client, req, maxRetries, retryDelay, true)
}

// doWithRetry retries transport errors, and 5xx answers when retry5xx is set.
func doWithRetry(client *http.Client, req *http.Request, maxRetries int, retryDelay time.Duration, retry5xx bool) (*http.Response, error) {
	var resp *http.Response
	var err error

	for i := 0; i <= maxRetries; i++ {

		if req.GetBody != nil {
			req.Body, _ = req.GetBody()
		}

		resp, err = client.Do(req)

		if err == nil && (resp.StatusCode < 500 || !retry5xx) {
			return resp, nil
		} else {
			logger.Log.Error().Err(err).Msg("request error")
		}

		if resp != nil {
			logger.Log.Debug().Msgf("%+v", resp)
			resp.Body.Close()
		}

		if i >= maxRetries {
			break
		}

		backoffDuration := time.Duration(math.Pow(2, float64(i))) * retryDelay
		logger.Log.Warn().Dur("backoff", backoffDuration).Msg("request failed, retrying")
		time.Sleep(backoffDuration)
	}

	return resp, fmt.Errorf("request failed after %d retries. Last error: %v", maxRetries, err)
}
