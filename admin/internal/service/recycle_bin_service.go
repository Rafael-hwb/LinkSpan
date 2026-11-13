package service

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"linkspan/admin/internal/dto/req"
	"linkspan/admin/internal/remote"
	"linkspan/internal/common/convention/result"
)

type RecycleBinService struct {
	groups *GroupService
	core   *remote.ShortLinkClient
}

func NewRecycleBinService(groups *GroupService, core *remote.ShortLinkClient) *RecycleBinService {
	return &RecycleBinService{groups: groups, core: core}
}

func (s *RecycleBinService) Save(ctx context.Context, request req.RecycleBinSaveReq) (result.Result[json.RawMessage], error) {
	request.GID = strings.TrimSpace(request.GID)
	if err := s.groups.RequireOwnedGroup(ctx, request.GID); err != nil {
		return result.Result[json.RawMessage]{}, err
	}
	return s.core.Call(ctx, http.MethodPost, "/recycle-bin/save", request)
}
