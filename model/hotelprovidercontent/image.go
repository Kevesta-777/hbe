package hotelprovidercontent

type Images struct {
	Images []*Image
}

type Image struct {
	Primary      bool
	Name         string
	Url          string
	ThumbnailUrl string
}
