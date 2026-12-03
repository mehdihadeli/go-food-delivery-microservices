package catalogs

import (
	"time"

	"emperror.dev/errors"
	"github.com/brianvoe/gofakeit/v6"
	datamodel "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/data/datamodels"
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

const (
	minSeedPrice = 100
	maxSeedPrice = 1000
)

func (ic *ServiceConfigurator) seedCatalogs(
	db *gorm.DB,
) error {
	err := seedDataManually(db)
	if err != nil {
		return err
	}

	return nil
}

func seedDataManually(gormDB *gorm.DB) error {
	var count int64

	// https://gorm.io/docs/advanced_query.html#Count
	gormDB.Model(&datamodel.ProductDataModel{}).Count(&count)

	if count > 0 {
		return nil
	}

	products := []*datamodel.ProductDataModel{
		{
			ID:          uuid.NewV4(),
			Name:        gofakeit.Name(),
			CreatedAt:   time.Now(),
			Description: gofakeit.AdjectiveDescriptive(),
			Price:       gofakeit.Price(minSeedPrice, maxSeedPrice),
		},
		{
			ID:          uuid.NewV4(),
			Name:        gofakeit.Name(),
			CreatedAt:   time.Now(),
			Description: gofakeit.AdjectiveDescriptive(),
			Price:       gofakeit.Price(minSeedPrice, maxSeedPrice),
		},
	}

	err := gormDB.CreateInBatches(products, len(products)).Error
	if err != nil {
		return errors.Wrap(err, "error in seed database")
	}

	return nil
}
