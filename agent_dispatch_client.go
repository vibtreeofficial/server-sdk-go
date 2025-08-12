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

type AgentDispatchClient struct {
	agentDispatchService media_router.AgentDispatchService
	authBase
}

func NewAgentDispatchServiceClient(url string, apiKey string, secretKey string, opts ...twirp.ClientOption) *AgentDispatchClient {
	url = ToHttpURL(url)
	client := media_router.NewAgentDispatchServiceProtobufClient(url, &http.Client{}, opts...)

	return &AgentDispatchClient{
		agentDispatchService: client,
		authBase: authBase{
			apiKey:    apiKey,
			apiSecret: secretKey,
		},
	}
}

func (c *AgentDispatchClient) CreateDispatch(ctx context.Context, req *media_router.CreateAgentDispatchRequest) (*media_router.AgentDispatch, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}

	return c.agentDispatchService.CreateDispatch(ctx, req)
}

func (c *AgentDispatchClient) DeleteDispatch(ctx context.Context, req *media_router.DeleteAgentDispatchRequest) (*media_router.AgentDispatch, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}

	return c.agentDispatchService.DeleteDispatch(ctx, req)
}

func (c *AgentDispatchClient) ListDispatch(ctx context.Context, req *media_router.ListAgentDispatchRequest) (*media_router.ListAgentDispatchResponse, error) {
	ctx, err := c.withAuth(ctx, withVideoGrant{RoomAdmin: true, Room: req.Room})
	if err != nil {
		return nil, err
	}

	return c.agentDispatchService.ListDispatch(ctx, req)
}
