package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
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

func (s *RecycleBinService) Page(ctx context.Context, request req.ShortLinkPageReq) (result.Result[json.RawMessage], error) {
	request.GID = strings.TrimSpace(request.GID)
	if err := s.groups.RequireOwnedGroup(ctx, request.GID); err != nil {
		return result.Result[json.RawMessage]{}, err
	}

	query := url.Values{}
	query.Set("gid", request.GID)
	query.Set("current", strconv.FormatInt(int64(request.Current), 10))
	query.Set("size", strconv.FormatInt(int64(request.Size), 10))

	return s.core.Call(ctx, http.MethodGet, "/recycle-bin/page?"+query.Encode(), nil)
}
