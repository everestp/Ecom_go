package orders

import (
	"context"
	"errors"
	"fmt"

	repo "github.com/everestp/ecom-go/internal/adapters/postgresql/sqlc"
	"github.com/jackc/pgx/v5"
)
var (
	ErrProductNotFound = errors.New("Product Not found")
	ErrProductNoStock  = errors.New("product has not enough stock")
)
type svc struct {
	repo *repo.Queries
	db *pgx.Conn
}

// PlaceOrder implements Service.
func (s *svc) PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error) {
	// validate payload
	if tempOrder.CustomerID == 0{
		return  repo.Order{}, fmt.Errorf("customer ID is  required")
	}
	if len(tempOrder.Items) == 0{
		return  repo.Order{}, fmt.Errorf(" at least One Items is Required")
	}

	tx ,err :=s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	defer tx.Rollback(ctx)
	qtx :=s.repo.WithTx(tx)
  // create an order
order ,err := qtx.CreateOrder(ctx, tempOrder.CustomerID)
if err != nil {
	return repo.Order{}, err
}

  // if product  does not exist
   for _ ,items := range tempOrder.Items{
	product , err:= qtx.FindProductByID(ctx, items.ProductID)
	if err != nil {
		return repo.Order{}, ErrProductNotFound
	}
	if product.Quantity < items.Quantity {
		return repo.Order{}, ErrProductNoStock
	}
	// create Order ITems
    _, err = qtx.CreateOrderItem(ctx, repo.CreateOrderItemParams{
		OrderID: order.ID,
		ProductID: items.ProductID,
		Quantity: items.Quantity,
		PriceCents: product.PriceInCents,
	})
	if err != nil {
		return repo.Order{}, err
	}

	// challenger Update the product stock Quantity
	
   }
   tx.Commit(ctx)
   return  order ,nil
}

func NewService(repo *repo.Queries, db *pgx.Conn) Service {
	return &svc{
		repo: repo,
		db: db,
		
	}
}
