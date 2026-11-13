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
	"linkspan/internal/common/convention/errorcode"
	"linkspan/internal/common/convention/exception"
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

func (s *RecycleBinService) Page(ctx context.Context, request req.RecycleBinPageReq) (result.Result[json.RawMessage], error) {
	gids, err := s.groups.ListOwnedGIDs(ctx)
	if err != nil {
		return result.Result[json.RawMessage]{}, err
	}
	if len(gids) == 0 {
		return result.Result[json.RawMessage]{}, &exception.ServiceError{Code: errorcode.ServiceError.Code, Message: "用户无分组信息"}
	}

	query := url.Values{}
	for _, gid := range gids {
		query.Add("gidList", gid)
	}
	query.Set("current", strconv.FormatInt(int64(request.Current), 10))
	query.Set("size", strconv.FormatInt(int64(request.Size), 10))
	return s.core.Call(ctx, http.MethodGet, "/recycle-bin/page?"+query.Encode(), nil)
}

func (s *RecycleBinService) Recover(ctx context.Context, request req.RecycleBinRecoverReq) (result.Result[json.RawMessage], error) {
	request.GID = strings.TrimSpace(request.GID)
	if err := s.groups.RequireOwnedGroup(ctx, request.GID); err != nil {
		return result.Result[json.RawMessage]{}, err
	}
	return s.core.Call(ctx, http.MethodPost, "/recycle-bin/recover", request)
}

func (s *RecycleBinService) Remove(ctx context.Context, request req.RecycleBinRemoveReq) (result.Result[json.RawMessage], error) {
	request.GID = strings.TrimSpace(request.GID)
	if err := s.groups.RequireOwnedGroup(ctx, request.GID); err != nil {
		return result.Result[json.RawMessage]{}, err
	}
	return s.core.Call(ctx, http.MethodPost, "/recycle-bin/remove", request)
}
