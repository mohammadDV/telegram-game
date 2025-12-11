package machmaking

import (
	"context"
	_ "embed"
	"errors"
	"strconv"
	"time"

	"fmt"

	"github.com/google/uuid"
	"github.com/mohammaddv/telegram-game/internal/entity"
	"github.com/mohammaddv/telegram-game/internal/repository"
	"github.com/redis/rueidis"
	"github.com/sirupsen/logrus"
)

//go:embed matchmaking.lua
var matchmakingScript string

var (
	ErrBadRedisResponse = errors.New("bad redis response")
	ErrTimeout          = errors.New("timeout")
)

type Matchmaking interface {
	Join(ctx context.Context, userId int64, timeout time.Duration) (entity.Lobby, bool, error)
	Leave(ctx context.Context, lobby entity.Lobby) error
}

var _ Matchmaking = &RedisMatchmaking{}

type RedisMatchmaking struct {
	redisClient       rueidis.Client
	matchmakingScript *rueidis.Lua
	lobby             repository.LobbyRepository
}

func NewRedisMatchmaking(redisClient rueidis.Client, lobby repository.LobbyRepository) *RedisMatchmaking {
	script := rueidis.NewLuaScript(matchmakingScript)
	return &RedisMatchmaking{
		redisClient:       redisClient,
		matchmakingScript: script,
		lobby:             lobby,
	}
}

type joinLobbyPubSubResponse struct {
	err     error
	lobbyId string
}

func (r *RedisMatchmaking) Join(ctx context.Context, userId int64, timeout time.Duration) (entity.Lobby, bool, error) {

	defer func() {
		removeFromQueue := r.redisClient.B().Zrem().Key("matchmaking").Member(strconv.FormatInt(userId, 10)).Build()
		r.redisClient.Do(ctx, removeFromQueue)
	}()

	resp, err := r.matchmakingScript.Exec(ctx, r.redisClient,
		[]string{"matchmaking", "matchmaking"},
		[]string{fmt.Sprint(MaxLobbyMembers - 1),
			strconv.FormatInt(time.Now().Add(-time.Minute*2).Unix(), 10),
			uuid.New().String(), strconv.FormatInt(userId, 10),
			strconv.FormatInt(time.Now().Unix(), 10),
		}).ToArray()
	if err != nil {
		logrus.WithError(err).Errorln("failed to join matchmaking")
		return entity.Lobby{}, false, err
	}

	// inside a queue: we must listen to the pubsub channel for the lobby id
	if len(resp) == 1 {
		cmd := r.redisClient.B().Brpop().
			Key(fmt.Sprintf("matchmaking:#{userId}")).Timeout(timeout.Seconds()).Build()
		result, err := r.redisClient.Do(ctx, cmd).AsStrSlice()
		if err != nil {
			if errors.Is(err, rueidis.Nil) {
				return entity.Lobby{}, false, ErrTimeout
			}
			logrus.WithError(err).Errorln("failed to listen to matchmaking")
			return entity.Lobby{}, false, err
		}
		if len(result) < 2 {
			return entity.Lobby{}, false, ErrTimeout
		}
		lobby, err := r.lobby.Get(ctx, entity.NewID("lobby", result[1]))
		return lobby, false, err
	}

	// found a lobby: we have created a lobby and returned the lobby id and the participants
	if len(resp) == 3 {
		lobbyId, _ := resp[1].ToString()
		lobby, err := r.lobby.Get(ctx, entity.NewID("lobby", lobbyId))
		return lobby, true, err
	}

	return entity.Lobby{}, false, ErrBadRedisResponse
}

func (r *RedisMatchmaking) Leave(ctx context.Context, lobby entity.Lobby) error {
	// Get the current lobby state
	currentLobby, err := r.lobby.Get(ctx, entity.NewID("lobby", lobby.ID))
	if err != nil {
		if errors.Is(err, repository.ErrorNotFound) {
			// Lobby already doesn't exist, nothing to do
			return nil
		}
		return err
	}

	// Mark lobby as inactive/closed
	currentLobby.State = "closed"
	if err := r.lobby.Save(ctx, currentLobby); err != nil {
		logrus.WithError(err).Errorln("failed to update lobby state")
		return err
	}

	// Remove users from matchmaking queue if they're still in it
	for _, participantID := range currentLobby.Participants {
		removeFromQueue := r.redisClient.B().Zrem().Key("matchmaking").Member(strconv.FormatInt(participantID, 10)).Build()
		r.redisClient.Do(ctx, removeFromQueue)
	}

	return nil
}
