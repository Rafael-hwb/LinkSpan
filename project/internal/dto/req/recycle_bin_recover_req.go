package req

type RecycleBinRecoverReq struct {
	GID          string `json:"gid" binding:"required,max=32"`
	FullShortURL string `json:"fullShortUrl" binding:"required,max=135"`
}
