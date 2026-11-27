package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"linkspan/internal/common/convention/errorcode"
	"linkspan/internal/common/convention/exception"
	"linkspan/project/internal/amap"
	"linkspan/project/internal/cache"
	"linkspan/project/internal/dao/entity"
	"linkspan/project/internal/dto/req"
	"linkspan/project/internal/dto/resp"
	"linkspan/project/internal/repository"
	"linkspan/project/internal/toolkit"

	"github.com/go-sql-driver/mysql"
)

type ShortLinkService struct {
	links      *repository.ShortLinkRepository
	routes     *repository.ShortLinkGotoRepository
	stats      *repository.LinkAccessStatsRepository
	cache      *cache.ShortLinkGotoCache
	bloom      *cache.ShortLinkBloom
	uv         *cache.ShortLinkUVCache
	uip        *cache.ShortLinkUIPCache
	locale     *repository.LinkLocaleStatsRepository
	locator    *amap.Client
	os         *repository.LinkOsStatsRepository
	browser    *repository.LinkBrowserStatsRepository
	accessLogs *repository.LinkAccessLogsRepository
}

func NewShortLinkService(links *repository.ShortLinkRepository, routes *repository.ShortLinkGotoRepository, stats *repository.LinkAccessStatsRepository, cache *cache.ShortLinkGotoCache, bloom *cache.ShortLinkBloom, uv *cache.ShortLinkUVCache, uip *cache.ShortLinkUIPCache, locale *repository.LinkLocaleStatsRepository, locator *amap.Client, os *repository.LinkOsStatsRepository, browser *repository.LinkBrowserStatsRepository, accessLogs *repository.LinkAccessLogsRepository) *ShortLinkService {
	return &ShortLinkService{
		links:      links,
		routes:     routes,
		stats:      stats,
		cache:      cache,
		bloom:      bloom,
		uv:         uv,
		uip:        uip,
		locale:     locale,
		locator:    locator,
		os:         os,
		browser:    browser,
		accessLogs: accessLogs,
	}
}

var ErrShortLinkNotFound = errors.New("short link not found")

// UVCookie 只在需要给浏览器下发新访客标识时非空。
// Handler 必须在 302 之前写入，失败跳转不要写。
type UVCookie struct {
	Value  string
	Path   string
	MaxAge int
}

const uvCookieMaxAge = 60 * 60 * 24 * 30

func (s *ShortLinkService) Create(ctx context.Context, request req.ShortLinkCreateReq) (resp.ShortLinkCreateResp, error) {
	var response resp.ShortLinkCreateResp
	link, err := buildShortLink(request)
	if err != nil {
		return response, err
	}

	link.Favicon = getFavicon(ctx, link.OriginURL)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	for attempt := 0; attempt < 10; attempt++ {
		var random [4]byte
		if _, err := rand.Read(random[:]); err != nil {
			return response, fmt.Errorf("生成短链接后缀失败: %w", err)
		}
		link.ShortURI = hex.EncodeToString(random[:])
		link.FullShortURL = link.Domain + "/" + link.ShortURI

		route := entity.ShortLinkGotoDO{GID: link.GID, FullShortURL: link.FullShortURL}
		err := s.links.WithTransaction(ctx, func(tx *sql.Tx) error {
			if err := s.links.Insert(ctx, tx, link); err != nil {
				return err
			}
			return s.routes.Insert(ctx, tx, route)
		})
		if err == nil {
			if err := s.cache.SetWithTTL(ctx, link.FullShortURL, link.OriginURL, toolkit.LinkCacheValidTime(link.ValidDate)); err != nil {
				return response, err
			}

			if err := s.bloom.Add(ctx, link.FullShortURL); err != nil {
				return response, err
			}
			return resp.ShortLinkCreateResp{
				GID: link.GID, OriginURL: link.OriginURL, FullShortURL: "http://" + link.FullShortURL,
			}, nil
		}
		var mysqlErr *mysql.MySQLError
		if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
			return response, err
		}
	}
	return response, errors.New("短链接标识重试次数已耗尽")
}

func buildShortLink(request req.ShortLinkCreateReq) (entity.ShortLinkDO, error) {
	var link entity.ShortLinkDO
	domain := strings.ToLower(strings.TrimSpace(request.Domain))
	if domain != "localhost:8002" {
		return link, &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "domain 须为 localhost:8002"}
	}
	origin := strings.TrimSpace(request.OriginURL)
	target, err := url.Parse(origin)
	if err != nil || target.Hostname() == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return link, &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "originUrl 须为完整的 HTTP 或 HTTPS 地址"}
	}
	gid := strings.TrimSpace(request.GID)
	if gid == "" {
		return link, &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "gid 不能为空"}
	}
	if request.CreatedType == nil || (*request.CreatedType != 0 && *request.CreatedType != 1) || request.ValidDateType == nil {
		return link, &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "请检查创建类型和有效期类型"}
	}

	var validDate *time.Time
	switch *request.ValidDateType {
	case 0:
		if request.ValidDate != nil {
			return link, &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "永久有效时 validDate 须为 null"}
		}
	case 1:
		if request.ValidDate == nil {
			return link, &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "自定义有效期需要 validDate"}
		}
		const layout = "2006-01-02 15:04:05"
		parsed, err := time.ParseInLocation(layout, *request.ValidDate, time.FixedZone("UTC+8", 8*60*60))
		if err != nil || parsed.Format(layout) != *request.ValidDate || !parsed.After(time.Now()) {
			return link, &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "validDate 须为未来的北京时间，格式为 yyyy-MM-dd HH:mm:ss"}
		}
		validDate = &parsed
	default:
		return link, &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "validDateType 须为 0 或 1"}
	}
	return entity.ShortLinkDO{
		Domain: domain, OriginURL: origin, GID: gid, CreatedType: *request.CreatedType,
		ValidDateType: *request.ValidDateType, ValidDate: validDate, Describe: request.Describe,
	}, nil
}

func (s *ShortLinkService) Page(ctx context.Context, request req.ShortLinkPageReq) (resp.ShortLinkPageResp, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	size := int64(request.Size)
	offset := (int64(request.Current) - 1) * size
	links, total, err := s.links.PageByGID(ctx, request.GID, size, offset)

	if err != nil {
		return resp.ShortLinkPageResp{}, err
	}

	result := resp.ShortLinkPageResp{
		Records: make([]resp.ShortLinkPageItem, 0, len(links)),
		Total:   total, Current: request.Current, Size: request.Size,
	}

	for _, link := range links {
		result.Records = append(result.Records, resp.ShortLinkPageItem{
			GID:          link.GID,
			FullShortURL: "http://" + link.FullShortURL,
			OriginURL:    link.OriginURL,
			Describe:     link.Describe,
			Favicon:      link.Favicon,
		})
	}

	return result, nil
}

func (s *ShortLinkService) Update(ctx context.Context, request req.ShortLinkUpdateReq) error {
	gid := strings.TrimSpace(request.GID)
	if gid != strings.TrimSpace(request.OriginGID) {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "本节仅支持同一分组内修改"}
	}

	const prefix = "localhost:8002/"
	fullShortURL := strings.TrimPrefix(strings.TrimSpace(request.FullShortURL), "http://")
	suffix, ok := strings.CutPrefix(fullShortURL, prefix)
	if !ok || len(suffix) != 8 {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "短地址格式错误"}
	}
	if _, err := hex.DecodeString(suffix); err != nil || suffix != strings.ToLower(suffix) {
		return &exception.ServiceError{Code: errorcode.ParameterInvalid.Code, Message: "短地址后缀格式错误"}
	}

	createdType := 0
	link, err := buildShortLink(req.ShortLinkCreateReq{
		Domain: "localhost:8002", OriginURL: request.OriginURL, GID: gid,
		CreatedType: &createdType, ValidDateType: request.ValidDateType,
		ValidDate: request.ValidDate, Describe: request.Describe,
	})
	if err != nil {
		return err
	}
	link.FullShortURL = fullShortURL

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return s.links.Update(ctx, link)
}

func (s *ShortLinkService) RestoreURL(ctx context.Context, fullShortURL, uvFromRequest, clientIP, userAgent string) (string, *UVCookie, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if origin, ok, err := s.cache.Get(ctx, fullShortURL); err != nil {
		return "", nil, err
	} else if ok {
		return origin, s.recordAccessStats(ctx, fullShortURL, "", uvFromRequest, clientIP, userAgent), nil
	}

	exists, err := s.bloom.Contains(ctx, fullShortURL)
	if err != nil {
		return "", nil, err
	}
	if !exists {
		return "", nil, ErrShortLinkNotFound
	}

	if isNull, err := s.cache.GetNull(ctx, fullShortURL); err != nil {
		return "", nil, err
	} else if isNull {
		return "", nil, ErrShortLinkNotFound
	}

	token, err := s.cache.Lock(ctx, fullShortURL)
	if err != nil {
		return "", nil, err
	}
	defer s.cache.Unlock(fullShortURL, token)

	if origin, ok, err := s.cache.Get(ctx, fullShortURL); err != nil {
		return "", nil, err
	} else if ok {
		return origin, s.recordAccessStats(ctx, fullShortURL, "", uvFromRequest, clientIP, userAgent), nil
	}

	route, err := s.routes.FindByFullShortURL(ctx, fullShortURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if err := s.cache.SetNull(ctx, fullShortURL); err != nil {
				return "", nil, err
			}
			return "", nil, ErrShortLinkNotFound
		}
		return "", nil, err
	}

	link, err := s.links.FindEnabledByGIDAndFullShortURL(ctx, route.GID, route.FullShortURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if err := s.cache.SetNull(ctx, fullShortURL); err != nil {
				return "", nil, err
			}
			return "", nil, ErrShortLinkNotFound
		}
		return "", nil, err
	}
	if link.ValidDate != nil && link.ValidDate.Before(time.Now()) {
		if err := s.cache.SetNull(ctx, fullShortURL); err != nil {
			return "", nil, err
		}
		return "", nil, ErrShortLinkNotFound
	}
	if err := s.cache.SetWithTTL(ctx, fullShortURL, link.OriginURL, toolkit.LinkCacheValidTime(link.ValidDate)); err != nil {
		return "", nil, err
	}

	return link.OriginURL, s.recordAccessStats(ctx, fullShortURL, route.GID, uvFromRequest, clientIP, userAgent), nil
}

var accessStatsTZ = time.FixedZone("UTC+8", 8*60*60)

func accessStatsTime(now time.Time) (date time.Time, hour, weekday int) {
	now = now.In(accessStatsTZ)
	weekday = int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return now, now.Hour(), weekday
}

func uvCookiePath(fullShortURL string) string {
	_, path, ok := strings.Cut(fullShortURL, "/")
	if !ok || path == "" {
		return "/"
	}
	return "/" + path
}

func newUVID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func (s *ShortLinkService) recordAccessStats(ctx context.Context, fullShortURL, gid, uvFromRequest, clientIP, userAgent string) *UVCookie {
	statsCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()

	var cookie *UVCookie
	uvID := strings.TrimSpace(uvFromRequest)
	if uvID == "" {
		generated, err := newUVID()
		if err != nil {
			log.Printf("短链接访问量统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
		} else {
			uvID = generated
			cookie = &UVCookie{Value: generated, Path: uvCookiePath(fullShortURL), MaxAge: uvCookieMaxAge}
		}
	}

	if strings.TrimSpace(gid) == "" {
		route, err := s.routes.FindByFullShortURL(statsCtx, fullShortURL)
		if err != nil {
			log.Printf("短链接访问量统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
			return cookie
		}
		gid = route.GID
	}

	uvDelta := 0
	uipDelta := 0
	clientIP = strings.TrimSpace(clientIP)
	if (uvID != "" && s.uv != nil) || (clientIP != "" && s.uip != nil) {
		redisCtx, redisCancel := context.WithTimeout(statsCtx, 400*time.Millisecond)
		if uvID != "" && s.uv != nil {
			added, err := s.uv.Add(redisCtx, fullShortURL, uvID)
			if err != nil {
				log.Printf("短链接访问量统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
			} else if added {
				uvDelta = 1
			}
		}
		if clientIP != "" && s.uip != nil {
			added, err := s.uip.Add(redisCtx, fullShortURL, clientIP)
			if err != nil {
				log.Printf("短链接访问量统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
			} else if added {
				uipDelta = 1
			}
		}
		redisCancel()
	}

	now, hour, weekday := accessStatsTime(time.Now())
	if err := s.stats.IncrAccessStats(statsCtx, entity.LinkAccessStatsDO{
		FullShortURL: fullShortURL,
		GID:          gid,
		Date:         now,
		PV:           1,
		UV:           uvDelta,
		UIP:          uipDelta,
		Hour:         hour,
		Weekday:      weekday,
	}); err != nil {
		log.Printf("短链接访问量统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
	} else {
		s.recordOsStats(ctx, fullShortURL, gid, userAgent, now)
		s.recordBrowserStats(ctx, fullShortURL, gid, userAgent, now)
		s.recordAccessLogs(ctx, fullShortURL, gid, uvID, clientIP, userAgent, now)
		s.recordLocaleStats(ctx, fullShortURL, gid, clientIP, now)
	}
	return cookie
}

func (s *ShortLinkService) recordOsStats(ctx context.Context, fullShortURL, gid, userAgent string, date time.Time) {
	if s.os == nil {
		return
	}
	osCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 200*time.Millisecond)
	defer cancel()

	if err := s.os.IncrOsStats(osCtx, entity.LinkOsStatsDO{
		FullShortURL: fullShortURL,
		GID:          gid,
		Date:         date,
		Cnt:          1,
		OS:           toolkit.OS(userAgent),
	}); err != nil {
		log.Printf("短链接操作系统访问统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
	}
}
func (s *ShortLinkService) recordBrowserStats(ctx context.Context, fullShortURL, gid, userAgent string, date time.Time) {
	if s.browser == nil {
		return
	}
	browserCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 200*time.Millisecond)
	defer cancel()

	if err := s.browser.IncrBrowserStats(browserCtx, entity.LinkBrowserStatsDO{
		FullShortURL: fullShortURL,
		GID:          gid,
		Date:         date,
		Cnt:          1,
		Browser:      toolkit.Browser(userAgent),
	}); err != nil {
		log.Printf("短链接浏览器访问统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
	}
}

func (s *ShortLinkService) recordAccessLogs(ctx context.Context, fullShortURL, gid, uvID, clientIP, userAgent string, now time.Time) {
	if s.accessLogs == nil {
		return
	}
	logsCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 200*time.Millisecond)
	defer cancel()

	if err := s.accessLogs.InsertAccessLog(logsCtx, entity.LinkAccessLogsDO{
		FullShortURL: fullShortURL,
		GID:          gid,
		User:         uvID,
		IP:           clientIP,
		Browser:      toolkit.Browser(userAgent),
		OS:           toolkit.OS(userAgent),
		CreateTime:   now,
	}); err != nil {
		log.Printf("短链接访问日志记录异常 fullShortUrl=%s error=%v", fullShortURL, err)
	}
}

func (s *ShortLinkService) recordLocaleStats(ctx context.Context, fullShortURL, gid, clientIP string, date time.Time) {
	if s.locale == nil || s.locator == nil || strings.TrimSpace(clientIP) == "" {
		return
	}
	localeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 300*time.Millisecond)
	defer cancel()

	loc, err := s.locator.Locate(localeCtx, clientIP)
	if err != nil {
		log.Printf("短链接地区访问统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
		return
	}
	province, city, adcode := loc.Province, loc.City, loc.Adcode
	if loc.Unknown {
		province, city, adcode = "未知", "未知", "未知"
	}
	if err := s.locale.IncrLocaleStats(localeCtx, entity.LinkLocaleStatsDO{
		FullShortURL: fullShortURL,
		GID:          gid,
		Date:         date,
		Cnt:          1,
		Province:     province,
		City:         city,
		Adcode:       adcode,
		Country:      "中国",
	}); err != nil {
		log.Printf("短链接地区访问统计异常 fullShortUrl=%s error=%v", fullShortURL, err)
	}
}
