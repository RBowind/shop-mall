package order_test

import (
	"context"
	"errors"
	"testing"

	apporder "shop-mall/backend/internal/application/order"
	"shop-mall/backend/internal/cart"
	domorder "shop-mall/backend/internal/order"
	"shop-mall/backend/internal/platform/database"
	"shop-mall/backend/internal/platform/uid"
	"shop-mall/backend/internal/product"
)

type rebuyOrderReader struct {
	order *database.Order
	err   error
}

func (r rebuyOrderReader) GetByUser(context.Context, uid.ID, uid.ID) (*database.Order, error) {
	return r.order, r.err
}

type rebuyProductReader struct {
	products map[uid.ID]database.Product
	missing  map[uid.ID]bool
	errs     map[uid.ID]error
}

func (r rebuyProductReader) GetByID(_ context.Context, id uid.ID) (database.Product, error) {
	if err := r.errs[id]; err != nil {
		return database.Product{}, err
	}
	if r.missing[id] {
		return database.Product{}, product.ErrProductNotFound
	}
	return r.products[id], nil
}

type rebuyAddCall struct {
	userID    uid.ID
	productID uid.ID
	quantity  int32
}

type rebuyCartAdder struct {
	calls []rebuyAddCall
	errs  map[uid.ID]error
	byID  map[uid.ID]cart.CartItemView
}

func (a *rebuyCartAdder) Add(_ context.Context, userID, productID uid.ID, quantity int32) (cart.CartItemView, error) {
	a.calls = append(a.calls, rebuyAddCall{userID: userID, productID: productID, quantity: quantity})
	if err := a.errs[productID]; err != nil {
		return cart.CartItemView{}, err
	}
	return a.byID[productID], nil
}

func TestRebuyUsecaseAddsOnSaleItemsAndSkipsOffSaleAndMissing(t *testing.T) {
	userID := uid.New()
	orderID := uid.New()
	onSaleA := uid.New()
	offSale := uid.New()
	missing := uid.New()
	onSaleB := uid.New()

	reader := rebuyOrderReader{order: &database.Order{
		ID:     orderID,
		UserID: userID,
		Items: []database.OrderItem{
			{ProductID: onSaleA, Quantity: 2},
			{ProductID: offSale, Quantity: 3},
			{ProductID: missing, Quantity: 1},
			{ProductID: onSaleB, Quantity: 4},
		},
	}}
	products := rebuyProductReader{
		products: map[uid.ID]database.Product{
			onSaleA: {ID: onSaleA, PricePoints: 250, Status: product.StatusOnSale},
			offSale: {ID: offSale, PricePoints: 100, Status: product.StatusOffSale},
			onSaleB: {ID: onSaleB, PricePoints: 50, Status: product.StatusOnSale},
		},
		missing: map[uid.ID]bool{missing: true},
	}
	adder := &rebuyCartAdder{
		byID: map[uid.ID]cart.CartItemView{
			onSaleA: {ProductID: onSaleA, Quantity: 2, Product: product.ProductView{ID: onSaleA, PricePoints: 250}},
			onSaleB: {ProductID: onSaleB, Quantity: 4, Product: product.ProductView{ID: onSaleB, PricePoints: 50}},
		},
	}
	usecase, err := apporder.NewRebuyUsecase(apporder.RebuyUsecaseDeps{
		Orders:   reader,
		Products: products,
		Cart:     adder,
	})
	if err != nil {
		t.Fatalf("new rebuy usecase: %v", err)
	}

	result, err := usecase.Execute(context.Background(), userID, orderID)
	if err != nil {
		t.Fatalf("execute rebuy: %v", err)
	}
	if result.OrderID != orderID {
		t.Fatalf("result order id = %s, want %s", result.OrderID, orderID)
	}
	if len(result.Added) != 2 {
		t.Fatalf("added items = %d, want 2: %+v", len(result.Added), result.Added)
	}
	if result.Added[0].ProductID != onSaleA || result.Added[1].ProductID != onSaleB {
		t.Fatalf("added product order = %s,%s want %s,%s",
			result.Added[0].ProductID, result.Added[1].ProductID, onSaleA, onSaleB)
	}
	if len(result.Skipped) != 2 {
		t.Fatalf("skipped items = %d, want 2: %+v", len(result.Skipped), result.Skipped)
	}
	if result.Skipped[0].ProductID != offSale || result.Skipped[0].Reason != domorder.RebuySkipOffSale {
		t.Fatalf("first skipped = %+v, want off_sale for %s", result.Skipped[0], offSale)
	}
	if result.Skipped[1].ProductID != missing || result.Skipped[1].Reason != domorder.RebuySkipProductNotFound {
		t.Fatalf("second skipped = %+v, want product_not_found for %s", result.Skipped[1], missing)
	}
	if len(adder.calls) != 2 {
		t.Fatalf("cart add calls = %d, want 2: %+v", len(adder.calls), adder.calls)
	}
	if adder.calls[0].productID != onSaleA || adder.calls[0].quantity != 2 {
		t.Fatalf("first add = %+v, want %s x2", adder.calls[0], onSaleA)
	}
	if adder.calls[1].productID != onSaleB || adder.calls[1].quantity != 4 {
		t.Fatalf("second add = %+v, want %s x4", adder.calls[1], onSaleB)
	}
}

func TestRebuyUsecaseReturnsOrderNotFoundWithoutCartWrites(t *testing.T) {
	userID := uid.New()
	orderID := uid.New()
	adder := &rebuyCartAdder{}
	usecase, err := apporder.NewRebuyUsecase(apporder.RebuyUsecaseDeps{
		Orders:   rebuyOrderReader{err: domorder.ErrOrderNotFound},
		Products: rebuyProductReader{},
		Cart:     adder,
	})
	if err != nil {
		t.Fatalf("new rebuy usecase: %v", err)
	}

	_, err = usecase.Execute(context.Background(), userID, orderID)
	if !errors.Is(err, domorder.ErrOrderNotFound) {
		t.Fatalf("execute error = %v, want ErrOrderNotFound", err)
	}
	if len(adder.calls) != 0 {
		t.Fatalf("cart add calls = %d, want 0", len(adder.calls))
	}
}

func TestRebuyUsecaseSkipsProductThatDisappearsDuringAdd(t *testing.T) {
	userID := uid.New()
	orderID := uid.New()
	productID := uid.New()
	adder := &rebuyCartAdder{errs: map[uid.ID]error{productID: cart.ErrCartProductNotFound}}
	usecase, err := apporder.NewRebuyUsecase(apporder.RebuyUsecaseDeps{
		Orders: rebuyOrderReader{order: &database.Order{
			ID:     orderID,
			UserID: userID,
			Items:  []database.OrderItem{{ProductID: productID, Quantity: 2}},
		}},
		Products: rebuyProductReader{products: map[uid.ID]database.Product{
			productID: {ID: productID, PricePoints: 100, Status: product.StatusOnSale},
		}},
		Cart: adder,
	})
	if err != nil {
		t.Fatalf("new rebuy usecase: %v", err)
	}

	result, err := usecase.Execute(context.Background(), userID, orderID)
	if err != nil {
		t.Fatalf("execute rebuy: %v", err)
	}
	if len(result.Added) != 0 {
		t.Fatalf("added items = %d, want 0", len(result.Added))
	}
	if len(result.Skipped) != 1 || result.Skipped[0].Reason != domorder.RebuySkipProductNotFound {
		t.Fatalf("skipped = %+v, want one product_not_found", result.Skipped)
	}
}

func TestNewRebuyUsecaseRequiresEveryDependency(t *testing.T) {
	adder := &rebuyCartAdder{}
	cases := []struct {
		name string
		deps apporder.RebuyUsecaseDeps
	}{
		{name: "orders", deps: apporder.RebuyUsecaseDeps{Products: rebuyProductReader{}, Cart: adder}},
		{name: "products", deps: apporder.RebuyUsecaseDeps{Orders: rebuyOrderReader{}, Cart: adder}},
		{name: "cart", deps: apporder.RebuyUsecaseDeps{Orders: rebuyOrderReader{}, Products: rebuyProductReader{}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := apporder.NewRebuyUsecase(tc.deps); err == nil {
				t.Fatalf("NewRebuyUsecase() error = nil, want error")
			}
		})
	}
}

func TestRebuyUsecaseRejectsZeroIDs(t *testing.T) {
	adder := &rebuyCartAdder{}
	usecase, err := apporder.NewRebuyUsecase(apporder.RebuyUsecaseDeps{
		Orders:   rebuyOrderReader{},
		Products: rebuyProductReader{},
		Cart:     adder,
	})
	if err != nil {
		t.Fatalf("new rebuy usecase: %v", err)
	}

	if _, err := usecase.Execute(context.Background(), uid.ID{}, uid.New()); !errors.Is(err, domorder.ErrOrderNotFound) {
		t.Fatalf("zero user error = %v, want ErrOrderNotFound", err)
	}
	if _, err := usecase.Execute(context.Background(), uid.New(), uid.ID{}); !errors.Is(err, domorder.ErrOrderNotFound) {
		t.Fatalf("zero order error = %v, want ErrOrderNotFound", err)
	}
	if len(adder.calls) != 0 {
		t.Fatalf("cart add calls = %d, want 0", len(adder.calls))
	}
}

func TestRebuyUsecaseRejectsUnconfiguredReceiver(t *testing.T) {
	var usecase *apporder.RebuyUsecase
	if _, err := usecase.Execute(context.Background(), uid.New(), uid.New()); err == nil {
		t.Fatal("Execute() error = nil, want error")
	}
}

func TestRebuyUsecasePropagatesOrderReadError(t *testing.T) {
	readErr := errors.New("order read failed")
	usecase, err := apporder.NewRebuyUsecase(apporder.RebuyUsecaseDeps{
		Orders:   rebuyOrderReader{err: readErr},
		Products: rebuyProductReader{},
		Cart:     &rebuyCartAdder{},
	})
	if err != nil {
		t.Fatalf("new rebuy usecase: %v", err)
	}

	if _, err := usecase.Execute(context.Background(), uid.New(), uid.New()); !errors.Is(err, readErr) {
		t.Fatalf("execute error = %v, want %v", err, readErr)
	}
}

func TestRebuyUsecasePropagatesProductReadError(t *testing.T) {
	userID := uid.New()
	orderID := uid.New()
	productID := uid.New()
	readErr := errors.New("product read failed")
	usecase, err := apporder.NewRebuyUsecase(apporder.RebuyUsecaseDeps{
		Orders: rebuyOrderReader{order: &database.Order{
			ID:     orderID,
			UserID: userID,
			Items:  []database.OrderItem{{ProductID: productID, Quantity: 1}},
		}},
		Products: rebuyProductReader{errs: map[uid.ID]error{productID: readErr}},
		Cart:     &rebuyCartAdder{},
	})
	if err != nil {
		t.Fatalf("new rebuy usecase: %v", err)
	}

	if _, err := usecase.Execute(context.Background(), userID, orderID); !errors.Is(err, readErr) {
		t.Fatalf("execute error = %v, want %v", err, readErr)
	}
}

func TestRebuyUsecasePropagatesCartAddError(t *testing.T) {
	userID := uid.New()
	orderID := uid.New()
	productID := uid.New()
	addErr := errors.New("cart add failed")
	usecase, err := apporder.NewRebuyUsecase(apporder.RebuyUsecaseDeps{
		Orders: rebuyOrderReader{order: &database.Order{
			ID:     orderID,
			UserID: userID,
			Items:  []database.OrderItem{{ProductID: productID, Quantity: 1}},
		}},
		Products: rebuyProductReader{products: map[uid.ID]database.Product{
			productID: {ID: productID, PricePoints: 100, Status: product.StatusOnSale},
		}},
		Cart: &rebuyCartAdder{errs: map[uid.ID]error{productID: addErr}},
	})
	if err != nil {
		t.Fatalf("new rebuy usecase: %v", err)
	}

	if _, err := usecase.Execute(context.Background(), userID, orderID); !errors.Is(err, addErr) {
		t.Fatalf("execute error = %v, want %v", err, addErr)
	}
}
