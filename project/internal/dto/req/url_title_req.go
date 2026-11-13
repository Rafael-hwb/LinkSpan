package req

type UrlTitleReq struct {
	URL string `form:"url" binding:"required"`
}
