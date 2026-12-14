package crypto

type Token struct {
	Symbol      string
	Name        string
	TotalSupply uint64
	Decimals    uint8
	Contract    string // адрес смарт-контракта
}
