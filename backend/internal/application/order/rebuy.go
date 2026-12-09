package order

import (
	"context"
	"errors"

	"shop-mall/backend/internal/cart"
	domorder "shop-mall/backend/internal/order"
	"shop-mall/backend/internal/platform/database"
	"shop-mall/backend/internal/platform/uid"
	"shop-mall/backend/internal/product"
)

// RebuyOrderReader reads a buyer-owned order with its item snapshots.
type RebuyOrderReader interface {
	GetByUser(ctx context.Context, userID, orderID uid.ID) (*database.Order, error)
}

// RebuyProductReader resolves the current product row for one snapshot.
type RebuyProductReader interface {
	GetByID(ctx context.Context, productID uid.ID) (database.Product, error)
}

// RebuyCartAdder is the existing cart add path. Rebuy calls it once per
// purchasable order item so the merge/accumulation rules stay in one place.
type RebuyCartAdder interface {
	Add(ctx context.Context, userID, productID uid.ID, quantity int32) (cart.CartItemView, error)
}

// RebuyUsecase turns a buyer-owned order's item snapshots into cart adds,
// skipping products that are off sale or no longer exist.
type RebuyUsecase struct {
	orders   RebuyOrderReader
	products RebuyProductReader
	cart     RebuyCartAdder
}

// RebuyUsecaseDeps is the dependency bundle for NewRebuyUsecase.
type RebuyUsecaseDeps struct {
	Orders   RebuyOrderReader
	Products RebuyProductReader
	Cart     RebuyCartAdder
}

// NewRebuyUsecase validates the dependency bundle and returns the usecase.
func NewRebuyUsecase(deps RebuyUsecaseDeps) (*RebuyUsecase, error) {
	if deps.Orders == nil {
		return nil, errors.New("rebuy usecase: order reader is required")
	}
	if deps.Products == nil {
		return nil, errors.New("rebuy usecase: product reader is required")
	}
	if deps.Cart == nil {
		return nil, errors.New("rebuy usecase: cart adder is required")
	}
	return &RebuyUsecase{orders: deps.Orders, products: deps.Products, cart: deps.Cart}, nil
}

// Execute adds every on-sale snapshot product to the buyer's cart and reports
// the skipped products. The order is read through the buyer-owned query, so a
// foreign or missing order surfaces as domorder.ErrOrderNotFound.
func (u *RebuyUsecase) Execute(ctx context.Context, userID, orderID uid.ID) (domorder.RebuyResult, error) {
	if u == nil || u.orders == nil || u.products == nil || u.cart == nil {
		return domorder.RebuyResult{}, errors.New("rebuy usecase is not configured")
	}
	if uid.IsZero(userID) || uid.IsZero(orderID) {
		return domorder.RebuyResult{}, domorder.ErrOrderNotFound
	}
	order, err := u.orders.GetByUser(ctx, userID, orderID)
	if err != nil {
		return domorder.RebuyResult{}, err
	}
	result := domorder.RebuyResult{
		OrderID: order.ID,
		Added:   make([]cart.CartItemView, 0, len(order.Items)),
		Skipped: make([]domorder.RebuySkippedItem, 0),
	}
	for _, item := range order.Items {
		productRow, err := u.products.GetByID(ctx, item.ProductID)
		switch {
		case errors.Is(err, product.ErrProductNotFound):
			result.Skipped = append(result.Skipped, domorder.RebuySkippedItem{
				ProductID: item.ProductID,
				Reason:    domorder.RebuySkipProductNotFound,
			})
			continue
		case err != nil:
			return domorder.RebuyResult{}, err
		}
		if productRow.Status != product.StatusOnSale {
			result.Skipped = append(result.Skipped, domorder.RebuySkippedItem{
				ProductID: item.ProductID,
				Reason:    domorder.RebuySkipOffSale,
			})
			continue
		}
		view, err := u.cart.Add(ctx, userID, item.ProductID, item.Quantity)
		if err != nil {
			if errors.Is(err, cart.ErrCartProductNotFound) {
				result.Skipped = append(result.Skipped, domorder.RebuySkippedItem{
					ProductID: item.ProductID,
					Reason:    domorder.RebuySkipProductNotFound,
				})
				continue
			}
			return domorder.RebuyResult{}, err
		}
		result.Added = append(result.Added, view)
	}
	return result, nil
}
