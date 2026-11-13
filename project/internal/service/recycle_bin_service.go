package service

import (
	"context"
	"encoding/hex"
	"linkspan/internal/common/convention/errorcode"
	"linkspan/internal/common/convention/exception"
	"linkspan/project/internal/cache"
	"linkspan/project/internal/dto/req"
	"linkspan/project/internal/dto/resp"
	"linkspan/project/internal/repository"
	"sort"
	"strings"
	"time"
)

type RecycleBinService struct {
	links *repository.ShortLinkRepository
	cache *cache.ShortLinkGotoCache
}

func NewRecycleBinService(links *repository.ShortLinkRepository, cache *cache.ShortLinkGotoCache) *RecycleBinService {
	return &RecycleBinService{links: links, cache: cache}
}

func (s *RecycleBinService) Save(ctx context.Context, request req.RecycleBinSaveReq) error {
	gid := strings.TrimSpace(request.GID)

	const prefix = "localhost:8002/"

	fullShortURL := strings.TrimPrefix(strings.TrimSpace(request.FullShortURL), "http://")
	suffix, ok := strings.CutPrefix(fullShortURL, prefix)
	if !ok || len(suffix) != 8 {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "短地址格式错误"}
	}
	if _, err := hex.DecodeString(suffix); err != nil || suffix != strings.ToLower(suffix) {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "短地址后缀格式错误"}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := s.links.MoveToRecycleBin(ctx, gid, fullShortURL); err != nil {
		return err
	}
	return s.cache.Delete(ctx, fullShortURL)
}

func (s *RecycleBinService) Page(ctx context.Context, request req.RecycleBinPageReq) (resp.ShortLinkPageResp, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	seen := make(map[string]struct{})
	gids := make([]string, 0, len(request.GidList))
	for _, gid := range request.GidList {
		gid = strings.TrimSpace(gid)
		if gid == "" {
			continue
		}
		if _, ok := seen[gid]; ok {
			continue
		}
		seen[gid] = struct{}{}
		gids = append(gids, gid)
	}
	links := make([]repository.RecycleBinLink, 0)
	for _, gid := range gids {
		rows, err := s.links.ListRecycleBinByGID(ctx, gid)
		if err != nil {
			return resp.ShortLinkPageResp{}, err
		}
		links = append(links, rows...)
	}
	sort.SliceStable(links, func(i, j int) bool {
		if !links[i].UpdateTime.Equal(links[j].UpdateTime) {
			return links[i].UpdateTime.After(links[j].UpdateTime)
		}
		return links[i].ID > links[j].ID
	})
	total := int64(len(links))
	size := int64(request.Size)
	offset := (int64(request.Current) - 1) * size
	result := resp.ShortLinkPageResp{
		Records: make([]resp.ShortLinkPageItem, 0),
		Total:   total, Current: request.Current, Size: request.Size,
	}
	if offset < total {
		end := offset + size
		if end > total {
			end = total
		}
		for _, link := range links[offset:end] {
			result.Records = append(result.Records, resp.ShortLinkPageItem{
				GID:          link.GID,
				FullShortURL: "http://" + link.FullShortURL,
				OriginURL:    link.OriginURL,
				Describe:     link.Describe,
				Favicon:      link.Favicon,
			})
		}
	}
	return result, nil
}

func (s *RecycleBinService) Recover(ctx context.Context, request req.RecycleBinRecoverReq) error {
	gid := strings.TrimSpace(request.GID)

	const prefix = "localhost:8002/"

	fullShortURL := strings.TrimPrefix(strings.TrimSpace(request.FullShortURL), "http://")
	suffix, ok := strings.CutPrefix(fullShortURL, prefix)
	if !ok || len(suffix) != 8 {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "短地址格式错误"}
	}

	if _, err := hex.DecodeString(suffix); err != nil || suffix != strings.ToLower(suffix) {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "短地址后缀格式错误"}
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := s.links.RecoverFromRecycleBin(ctx, gid, fullShortURL); err != nil {
		return err
	}
	return s.cache.DeleteNull(ctx, fullShortURL)
}

func (s *RecycleBinService) Remove(ctx context.Context, request req.RecycleBinRemoveReq) error {
	gid := strings.TrimSpace(request.GID)

	const prefix = "localhost:8002/"

	fullShortURL := strings.TrimPrefix(strings.TrimSpace(request.FullShortURL), "http://")
	suffix, ok := strings.CutPrefix(fullShortURL, prefix)
	if !ok || len(suffix) != 8 {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "短地址格式错误"}
	}

	if _, err := hex.DecodeString(suffix); err != nil || suffix != strings.ToLower(suffix) {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "短地址后缀格式错误"}
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.links.RemoveFromRecycleBin(ctx, gid, fullShortURL)
}
