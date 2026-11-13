package service

import (
	"context"
	"encoding/hex"
	"linkspan/internal/common/convention/errorcode"
	"linkspan/internal/common/convention/exception"
	"linkspan/project/internal/cache"
	"linkspan/project/internal/dto/req"
	"linkspan/project/internal/repository"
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
