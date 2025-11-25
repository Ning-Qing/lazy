package model

type Goods struct {
	ID       uint   `gorm:"primarykey" json:"id" jsonschema:"the ID of the goods"`
	Name     string `json:"name" jsonschema:"the name of the goods"`
	Location string `json:"location" jsonschema:"the location of the goods"`
}

func (g *Goods) Create() error {
	if err := db.Create(g).Error; err != nil {
		return err
	}
	return nil
}

func (g *Goods) Get(id uint) error {
	if err := db.First(g, id).Error; err != nil {
		return err
	}
	return nil
}

func (g *Goods) List(page, size int) ([]Goods, int64, error) {
	count, err := g.Count()
	if err != nil {
		return nil, 0, err
	}
	var goods []Goods
	if err := db.Limit(size).Offset((page - 1) * size).Find(&goods).Error; err != nil {
		return nil, 0, err
	}
	return goods, count, nil
}

func (g *Goods) Count() (int64, error) {
	var count int64
	if err := db.Model(g).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
