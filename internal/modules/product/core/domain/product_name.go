package domain

type ProductName string

func (n ProductName) IsValid() bool {
	if len(n) == 0 {
		return false
	}

	if len(n) > 10 {
		return false
	}
	return true
}

func (n ProductName) String() string {
	return string(n)
}

func NewProductName(name string) (ProductName, error) {
	pName := ProductName(name)
	if !pName.IsValid() {
		return "", ErrInvalidProductName
	}
	return pName, nil
}
