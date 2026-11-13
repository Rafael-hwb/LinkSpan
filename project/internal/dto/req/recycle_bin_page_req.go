package req

type RecycleBinPageReq struct {
	GidList []string `form:"gidList" binding:"required,min=1,dive,required,max=32"`
	Current int32    `form:"current" binding:"required,min=1"`
	Size    int32    `form:"size" binding:"required,min=1,max=100"`
}
