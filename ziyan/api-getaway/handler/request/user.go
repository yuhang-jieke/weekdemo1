package request

type Create struct {
	Name string `form:"name"  binding:"required"`
}
