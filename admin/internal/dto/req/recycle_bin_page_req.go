package req

type RecycleBinPageReq struct {
	Current int32 `form:"current" binding:"required,min=1"`
	Size    int32 `form:"size" binding:"required,min=1,max=100"`
}
