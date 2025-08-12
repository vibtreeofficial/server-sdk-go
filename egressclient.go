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

	media_router "github.com/vibtreeofficial/protocol/media-router"
	"github.com/twitchtv/twirp"
)

type EgressClient struct {
	egressClient media_router.Egress
	authBase
}

func NewEgressClient(url string, apiKey string, secretKey string, opts ...twirp.ClientOption) *EgressClient {
	url = ToHttpURL(url)
	client := media_router.NewEgressProtobufClient(url, &http.Client{}, opts...)
	return &EgressClient{
		egressClient: client,
		authBase: authBase{
			apiKey:    apiKey,
			apiSecret: secretKey,
		},
	}
}

func (c *EgressClient) StartRoomCompositeEgress(ctx context.Context, req *media_router.RoomCompositeEgressRequest) (*media_router.EgressInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.StartRoomCompositeEgress(ctx, req)
}

func (c *EgressClient) StartParticipantEgress(ctx context.Context, req *media_router.ParticipantEgressRequest) (*media_router.EgressInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.StartParticipantEgress(ctx, req)
}

func (c *EgressClient) StartTrackCompositeEgress(ctx context.Context, req *media_router.TrackCompositeEgressRequest) (*media_router.EgressInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.StartTrackCompositeEgress(ctx, req)
}

func (c *EgressClient) StartTrackEgress(ctx context.Context, req *media_router.TrackEgressRequest) (*media_router.EgressInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.StartTrackEgress(ctx, req)
}

func (c *EgressClient) StartWebEgress(ctx context.Context, req *media_router.WebEgressRequest) (*media_router.EgressInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.StartWebEgress(ctx, req)
}

func (c *EgressClient) UpdateLayout(ctx context.Context, req *media_router.UpdateLayoutRequest) (*media_router.EgressInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.UpdateLayout(ctx, req)
}

func (c *EgressClient) UpdateStream(ctx context.Context, req *media_router.UpdateStreamRequest) (*media_router.EgressInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.UpdateStream(ctx, req)
}

func (c *EgressClient) ListEgress(ctx context.Context, req *media_router.ListEgressRequest) (*media_router.ListEgressResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.ListEgress(ctx, req)
}

func (c *EgressClient) StopEgress(ctx context.Context, req *media_router.StopEgressRequest) (*media_router.EgressInfo, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomRecord: true})
	if err != nil {
		return nil, err
	}
	return c.egressClient.StopEgress(ctx, req)
}
