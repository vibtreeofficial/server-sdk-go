// Copyright 2023 Vibtree, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package lksdk

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/vibtreeofficial/protocol/auth"
	media_router "github.com/vibtreeofficial/protocol/media-router"
	"github.com/twitchtv/twirp"
)

type RoomServiceClient struct {
	roomService media_router.RoomService
	authBase
}

func NewRoomServiceClient(url string, apiKey string, secretKey string, opts ...twirp.ClientOption) *RoomServiceClient {
	url = ToHttpURL(url)
	client := media_router.NewRoomServiceProtobufClient(url, &http.Client{}, opts...)
	return &RoomServiceClient{
		roomService: client,
		authBase: authBase{
			apiKey:    apiKey,
			apiSecret: secretKey,
		},
	}
}

func (c *RoomServiceClient) CreateRoom(ctx context.Context, req *media_router.CreateRoomRequest) (*media_router.Room, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomCreate: true})
	if err != nil {
		return nil, err
	}

	return c.roomService.CreateRoom(ctx, req)
}

func (c *RoomServiceClient) ListRooms(ctx context.Context, req *media_router.ListRoomsRequest) (*media_router.ListRoomsResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomList: true})
	if err != nil {
		return nil, err
	}

	return c.roomService.ListRooms(ctx, req)
}

func (c *RoomServiceClient) DeleteRoom(ctx context.Context, req *media_router.DeleteRoomRequest) (*media_router.DeleteRoomResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomCreate: true})
	if err != nil {
		return nil, err
	}

	return c.roomService.DeleteRoom(ctx, req)
}

func (c *RoomServiceClient) ListParticipants(ctx context.Context, req *media_router.ListParticipantsRequest) (*media_router.ListParticipantsResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}

	return c.roomService.ListParticipants(ctx, req)
}

func (c *RoomServiceClient) GetParticipant(ctx context.Context, req *media_router.RoomParticipantIdentity) (*media_router.ParticipantInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}

	return c.roomService.GetParticipant(ctx, req)
}

func (c *RoomServiceClient) RemoveParticipant(ctx context.Context, req *media_router.RoomParticipantIdentity) (*media_router.RemoveParticipantResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}

	return c.roomService.RemoveParticipant(ctx, req)
}

func (c *RoomServiceClient) MutePublishedTrack(ctx context.Context, req *media_router.MuteRoomTrackRequest) (*media_router.MuteRoomTrackResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}

	return c.roomService.MutePublishedTrack(ctx, req)
}

func (c *RoomServiceClient) UpdateParticipant(ctx context.Context, req *media_router.UpdateParticipantRequest) (*media_router.ParticipantInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}
	return c.roomService.UpdateParticipant(ctx, req)
}

func (c *RoomServiceClient) UpdateSubscriptions(ctx context.Context, req *media_router.UpdateSubscriptionsRequest) (*media_router.UpdateSubscriptionsResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}
	return c.roomService.UpdateSubscriptions(ctx, req)
}

func (c *RoomServiceClient) UpdateRoomMetadata(ctx context.Context, req *media_router.UpdateRoomMetadataRequest) (*media_router.Room, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}
	return c.roomService.UpdateRoomMetadata(ctx, req)
}

func (c *RoomServiceClient) SendData(ctx context.Context, req *media_router.SendDataRequest) (*media_router.SendDataResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}
	// add a nonce to enable receiver to de-dupe
	bytes, err := uuid.New().MarshalBinary()
	if err == nil {
		req.Nonce = bytes
	}
	return c.roomService.SendData(ctx, req)
}

func (c *RoomServiceClient) CreateToken() *auth.AccessToken {
	return auth.NewAccessToken(c.apiKey, c.apiSecret)
}
