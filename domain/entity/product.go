package entity

type Product struct {
	IdProduct       int
	NameProduct     string
	CodebarProduct  string
	PriceProduct    float64
	StockProduct    int
	GroupProduct    string
	SubgroupProduct string
	EnableProduct   bool
}

func ProductInput(prodprince float64) float64 {

	prodprince *= 0.99

	return prodprince

}
