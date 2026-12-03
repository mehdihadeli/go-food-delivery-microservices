package unittestfixtures

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"emperror.dev/errors"
	"github.com/brianvoe/gofakeit/v6"
	"github.com/glebarez/sqlite"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/mocks"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	defaultLogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/defaultlogger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/gromlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/helpers/gormextensions"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/config"
	productmappings "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/configurations/mappings"
	datamodel "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/data/datamodels"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/data/dbcontext"
	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"gorm.io/gorm"
)

const (
	minSeedProductPrice = 100
	maxSeedProductPrice = 1000
)

type UnitTestSharedFixture struct {
	Cfg *config.AppOptions
	Log logger.Logger
	suite.Suite
	Products         []*datamodel.ProductDataModel
	Bus              *mocks.Bus
	Tracer           trace.Tracer
	CatalogDBContext *dbcontext.CatalogsGormDBContext
	Mapper           *mapper.Mapper
	Ctx              context.Context
	dbFilePath       string
}

func NewUnitTestSharedFixture(t *testing.T) *UnitTestSharedFixture {
	t.Helper()

	// we could use EmptyLogger if we don't want to log anything
	log := defaultLogger.GetLogger()
	cfg := &config.AppOptions{}

	// empty tracer, just for testing
	nopetracer := noop.NewTracerProvider()
	testTracer := nopetracer.Tracer("test_tracer")

	// each fixture gets its own database file, so packages running in parallel don't share one
	unit := &UnitTestSharedFixture{
		Cfg:        cfg,
		Log:        log,
		Tracer:     testTracer,
		dbFilePath: filepath.Join(t.TempDir(), "sqlite.db"),
	}

	return unit
}

func (c *UnitTestSharedFixture) BeginTx() {
	c.Log.Info("starting transaction")
	// seems when we `Begin` a transaction on gorm.DB (with SQLLite in-memory) our previous gormDB before transaction will remove and the new gormDB with tx will go on the memory
	tx := c.CatalogDBContext.DB().Begin()
	gormContext := gormextensions.SetTxToContext(c.Ctx, tx)
	c.Ctx = gormContext
}

func (c *UnitTestSharedFixture) CommitTx() {
	tx := gormextensions.GetTxFromContextIfExists(c.Ctx)
	if tx != nil {
		c.Log.Info("committing transaction")
		tx.Commit()
	}
}

/// Shared Hooks

func (c *UnitTestSharedFixture) SetupSuite() {
}

func (c *UnitTestSharedFixture) TearDownSuite() {
}

func (c *UnitTestSharedFixture) SetupTest() {
	ctx := context.Background()
	c.Ctx = ctx

	c.setupBus()

	c.setupDB()

	c.Mapper = mapper.NewMapper()
	err := productmappings.ConfigureProductsMappings(c.Mapper)
	c.Require().NoError(err)
}

func (c *UnitTestSharedFixture) TearDownTest() {
	err := c.cleanupDB()
	c.Require().NoError(err)
}

func (c *UnitTestSharedFixture) setupBus() {
	// create new mocks
	bus := &mocks.Bus{}

	bus.On("PublishMessage", mock.Anything, mock.Anything, mock.Anything).
		Return(nil)
	c.Bus = bus
}

func (c *UnitTestSharedFixture) setupDB() {
	dbContext := c.createSQLLiteDBContext()
	c.CatalogDBContext = dbContext

	c.initDB(dbContext)
}

func (c *UnitTestSharedFixture) createSQLLiteDBContext() *dbcontext.CatalogsGormDBContext {
	// https://gorm.io/docs/connecting_to_the_database.html#SQLite
	// https://github.com/glebarez/sqlite
	// https://www.connectionstrings.com/sqlite/
	gormSQLLiteDB, err := gorm.Open(
		sqlite.Open(c.dbFilePath),
		&gorm.Config{
			Logger: gromlog.NewGormCustomLogger(defaultLogger.GetLogger()),
		})
	c.Require().NoError(err)

	dbContext := dbcontext.NewCatalogsDBContext(gormSQLLiteDB)

	return dbContext
}

func (c *UnitTestSharedFixture) initDB(dbContext *dbcontext.CatalogsGormDBContext) {
	// migrations for our database
	err := migrateGorm(dbContext)
	c.Require().NoError(err)

	// seed data for our tests
	items, err := seedDataManually(dbContext)
	c.Require().NoError(err)

	c.Products = items
}

func (c *UnitTestSharedFixture) cleanupDB() error {
	sqldb, err := c.CatalogDBContext.DB().DB()
	if err != nil {
		return err
	}

	e := sqldb.Close()
	c.Require().NoError(e)

	// removing sql-lite file
	err = os.Remove(c.dbFilePath)

	return err
}

func migrateGorm(dbContext *dbcontext.CatalogsGormDBContext) error {
	err := dbContext.DB().AutoMigrate(&datamodel.ProductDataModel{})
	if err != nil {
		return err
	}

	return nil
}

func seedDataManually(
	dbContext *dbcontext.CatalogsGormDBContext,
) ([]*datamodel.ProductDataModel, error) {
	products := []*datamodel.ProductDataModel{
		{
			ID:          uuid.NewV4(),
			Name:        gofakeit.Name(),
			CreatedAt:   time.Now(),
			Description: gofakeit.AdjectiveDescriptive(),
			Price:       gofakeit.Price(minSeedProductPrice, maxSeedProductPrice),
		},
		{
			ID:          uuid.NewV4(),
			Name:        gofakeit.Name(),
			CreatedAt:   time.Now(),
			Description: gofakeit.AdjectiveDescriptive(),
			Price:       gofakeit.Price(minSeedProductPrice, maxSeedProductPrice),
		},
	}

	// seed data
	err := dbContext.DB().CreateInBatches(products, len(products)).Error
	if err != nil {
		return nil, errors.Wrap(err, "error in seed database")
	}

	return products, nil
}
