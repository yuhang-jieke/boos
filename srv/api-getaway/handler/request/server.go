package request

type TousAdd struct {
	Title   string `form:"title"   binding:"required"`
	Content string `form:"content"  binding:"required"`
	TypeId  int    `form:"type_id"  binding:"required"`
}
