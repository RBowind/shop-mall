package e2e

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	apporder "shop-mall/backend/internal/application/order"
	"shop-mall/backend/internal/cart"
	domorder "shop-mall/backend/internal/order"
	"shop-mall/backend/internal/platform/database"
	"shop-mall/backend/internal/platform/uid"
	"shop-mall/backend/internal/product"
)

type rebuySeedItem struct {
	ProductID     string
	PriceSnapshot int64
	Quantity      int32
}

type rebuyOrderState struct {
	Status      string
	TotalPoints int64
	PaidAt      time.Time
}

func (h *Harness) seedRebuyOrder(t *testing.T, userID, orderNo, status string, items []rebuySeedItem) string {
	t.Helper()
	parsedUser, err := uid.ParseCanonical(userID)
	if err != nil {
		t.Fatalf("parse buyer id: %v", err)
	}
	orderID := uid.New()
	var total int64
	for _, item := range items {
		total += item.PriceSnapshot * int64(item.Quantity)
	}
	if total <= 0 {
		total = 1
	}
	if err := h.DB.Exec(
		`INSERT INTO orders (id, order_no, user_id, client_token, request_hash, status, total_points, receiver, phone, address)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		orderID, orderNo, parsedUser, orderNo, strings.Repeat("a", 64), status, total,
		"接收人", "13800138000", "北京市朝阳区 建国路 88 号",
	).Error; err != nil {
		t.Fatalf("seed order: %v", err)
	}
	for _, item := range items {
		productID, err := uid.ParseCanonical(item.ProductID)
		if err != nil {
			t.Fatalf("parse product id: %v", err)
		}
		if err := h.DB.Exec(
			`INSERT INTO order_items (id, order_id, product_id, product_name, product_image, price_snapshot, quantity)
			 VALUES (?, ?, ?, ?, '', ?, ?)`,
			uid.New(), orderID, productID, "snapshot name", item.PriceSnapshot, item.Quantity,
		).Error; err != nil {
			t.Fatalf("seed order item: %v", err)
		}
	}
	return orderID.String()
}

func (h *Harness) rebuyOrderState(t *testing.T, orderID string) rebuyOrderState {
	t.Helper()
	id, err := uid.ParseCanonical(orderID)
	if err != nil {
		t.Fatalf("parse order id: %v", err)
	}
	var state rebuyOrderState
	if err := h.DB.Raw(`SELECT status, total_points, paid_at FROM orders WHERE id = ?`, id).Scan(&state).Error; err != nil {
		t.Fatalf("read order state: %v", err)
	}
	return state
}

func (h *Harness) rebuySnapshotPrice(t *testing.T, orderID, productID string) int64 {
	t.Helper()
	oid, err := uid.ParseCanonical(orderID)
	if err != nil {
		t.Fatalf("parse order id: %v", err)
	}
	pid, err := uid.ParseCanonical(productID)
	if err != nil {
		t.Fatalf("parse product id: %v", err)
	}
	var price int64
	if err := h.DB.Raw(`SELECT price_snapshot FROM order_items WHERE order_id = ? AND product_id = ?`, oid, pid).Scan(&price).Error; err != nil {
		t.Fatalf("read snapshot price: %v", err)
	}
	return price
}

func rebuyList(t *testing.T, data map[string]any, key string) []map[string]any {
	t.Helper()
	value, ok := data[key]
	if !ok {
		t.Fatalf("response data missing %q: %v", key, data)
	}
	raw, ok := value.([]any)
	if !ok {
		t.Fatalf("response data %q is %T, want array", key, value)
	}
	out := make([]map[string]any, 0, len(raw))
	for _, entry := range raw {
		item, ok := entry.(map[string]any)
		if !ok {
			t.Fatalf("response data %q item is %T, want object", key, entry)
		}
		out = append(out, item)
	}
	return out
}

func rebuySkippedReason(t *testing.T, skipped []map[string]any, productID string) string {
	t.Helper()
	for _, item := range skipped {
		if readString(t, item, "product_id") == productID {
			return readString(t, item, "reason")
		}
	}
	t.Fatalf("skipped does not contain product %s: %v", productID, skipped)
	return ""
}

func rebuyOrderNo() string {
	return fmt.Sprintf("REBUY-%d", time.Now().UnixNano())
}

// contract: B1
// contract: B9
func TestSpecOrderRebuyB1_B9_OwnOrderAddsSnapshotProductsAndKeepsOrder(t *testing.T) {
	h := NewHarness(t, testDB)
	h.RegisterBuyer("code-rebuy-b1", "rebuy-b1-openid")
	token, user := h.BuyerLogin("code-rebuy-b1")
	userID := readString(t, user, "id")
	productID := h.SeedProduct("Rebuy B1 Widget", 250, 10, "on_sale")
	orderID := h.seedRebuyOrder(t, userID, rebuyOrderNo(), "paid", []rebuySeedItem{
		{ProductID: productID, PriceSnapshot: 100, Quantity: 2},
	})
	before := h.rebuyOrderState(t, orderID)

	resp := h.BuyerDo(token, http.MethodPost, "/api/v1/orders/"+orderID+"/rebuy", nil, nil)
	env, _ := h.Decode(resp)
	h.AssertTraceID(resp, env)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rebuy status = %d body=%s, want 200", resp.StatusCode, env.Message)
	}
	if env.Code != 0 {
		t.Fatalf("rebuy business code = %d, want 0", env.Code)
	}
	data := jsonMap(t, env.Data)
	if got := readString(t, data, "order_id"); got != orderID {
		t.Fatalf("rebuy order_id = %s, want %s", got, orderID)
	}
	added := rebuyList(t, data, "added")
	if len(added) != 1 {
		t.Fatalf("added length = %d, want 1: %v", len(added), added)
	}
	if got := readString(t, added[0], "product_id"); got != productID {
		t.Fatalf("added product_id = %s, want %s", got, productID)
	}
	if got := added[0]["quantity"].(float64); got != 2 {
		t.Fatalf("added quantity = %v, want 2", got)
	}
	if skipped := rebuyList(t, data, "skipped"); len(skipped) != 0 {
		t.Fatalf("skipped = %v, want empty", skipped)
	}
	userUUID, err := uid.ParseCanonical(userID)
	if err != nil {
		t.Fatalf("parse buyer id: %v", err)
	}
	productUUID, err := uid.ParseCanonical(productID)
	if err != nil {
		t.Fatalf("parse product id: %v", err)
	}
	assertCartRow(t, h.DB, userUUID, productUUID, 1, 2)

	after := h.rebuyOrderState(t, orderID)
	if after != before {
		t.Fatalf("order state changed: before=%+v after=%+v", before, after)
	}
	if got := h.rebuySnapshotPrice(t, orderID, productID); got != 100 {
		t.Fatalf("order item price_snapshot = %d, want 100", got)
	}
}

// contract: B2
func TestSpecOrderRebuyB2_ForeignOrderRejected404WithoutSideEffects(t *testing.T) {
	h := NewHarness(t, testDB)
	h.RegisterBuyer("code-rebuy-b2-owner", "rebuy-b2-owner-openid")
	h.RegisterBuyer("code-rebuy-b2-other", "rebuy-b2-other-openid")
	ownerToken, owner := h.BuyerLogin("code-rebuy-b2-owner")
	otherToken, _ := h.BuyerLogin("code-rebuy-b2-other")
	ownerID := readString(t, owner, "id")
	productID := h.SeedProduct("Rebuy B2 Widget", 100, 10, "on_sale")
	orderID := h.seedRebuyOrder(t, ownerID, rebuyOrderNo(), "paid", []rebuySeedItem{
		{ProductID: productID, PriceSnapshot: 100, Quantity: 2},
	})
	before := h.rebuyOrderState(t, orderID)

	resp := h.BuyerDo(otherToken, http.MethodPost, "/api/v1/orders/"+orderID+"/rebuy", nil, nil)
	env, _ := h.Decode(resp)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("foreign rebuy status = %d body=%s, want 404", resp.StatusCode, env.Message)
	}
	if env.Code == 0 {
		t.Fatalf("foreign rebuy business code = 0, want non-zero")
	}
	if after := h.rebuyOrderState(t, orderID); after != before {
		t.Fatalf("foreign rebuy changed order: before=%+v after=%+v", before, after)
	}
	var cartRows int64
	if err := h.DB.Raw(`SELECT count(*) FROM cart_items`).Scan(&cartRows).Error; err != nil {
		t.Fatalf("count cart rows: %v", err)
	}
	if cartRows != 0 {
		t.Fatalf("cart rows after foreign rebuy = %d, want 0", cartRows)
	}

	resp = h.BuyerDo(ownerToken, http.MethodPost, "/api/v1/orders/"+orderID+"/rebuy", nil, nil)
	env, _ = h.Decode(resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("owner rebuy status = %d body=%s, want 200", resp.StatusCode, env.Message)
	}
}

// contract: B3
func TestSpecOrderRebuyB3_UnauthenticatedAndInvalidOrderIDRejected(t *testing.T) {
	h := NewHarness(t, testDB)
	token, _ := h.BuyerLogin("code-buyer-a")

	resp := h.BuyerDo("", http.MethodPost, "/api/v1/orders/"+uid.New().String()+"/rebuy", nil, nil)
	env, _ := h.Decode(resp)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated rebuy status = %d body=%s, want 401", resp.StatusCode, env.Message)
	}
	if env.Code == 0 {
		t.Fatalf("unauthenticated rebuy business code = 0, want non-zero")
	}

	resp = h.BuyerDo(token, http.MethodPost, "/api/v1/orders/not-an-order-id/rebuy", nil, nil)
	env, _ = h.Decode(resp)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid order id status = %d body=%s, want 400", resp.StatusCode, env.Message)
	}

	resp = h.BuyerDo(token, http.MethodPost, "/api/v1/orders/"+uid.New().String()+"/rebuy", nil, nil)
	env, _ = h.Decode(resp)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing order status = %d body=%s, want 404", resp.StatusCode, env.Message)
	}
	var cartRows int64
	if err := h.DB.Raw(`SELECT count(*) FROM cart_items`).Scan(&cartRows).Error; err != nil {
		t.Fatalf("count cart rows: %v", err)
	}
	if cartRows != 0 {
		t.Fatalf("cart rows = %d, want 0", cartRows)
	}
}

// contract: B4
func TestSpecOrderRebuyB4_UsesCurrentPriceNotSnapshot(t *testing.T) {
	h := NewHarness(t, testDB)
	h.RegisterBuyer("code-rebuy-b4", "rebuy-b4-openid")
	token, user := h.BuyerLogin("code-rebuy-b4")
	userID := readString(t, user, "id")
	productID := h.SeedProduct("Rebuy B4 Widget", 300, 10, "on_sale")
	orderID := h.seedRebuyOrder(t, userID, rebuyOrderNo(), "paid", []rebuySeedItem{
		{ProductID: productID, PriceSnapshot: 100, Quantity: 2},
	})

	resp := h.BuyerDo(token, http.MethodPost, "/api/v1/orders/"+orderID+"/rebuy", nil, nil)
	env, _ := h.Decode(resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rebuy status = %d body=%s, want 200", resp.StatusCode, env.Message)
	}
	added := rebuyList(t, jsonMap(t, env.Data), "added")
	if len(added) != 1 {
		t.Fatalf("added length = %d, want 1", len(added))
	}
	productView, ok := added[0]["product"].(map[string]any)
	if !ok {
		t.Fatalf("added product is %T, want object", added[0]["product"])
	}
	if got := readString(t, productView, "price_points"); got != "300" {
		t.Fatalf("cart product price_points = %s, want current price 300", got)
	}
	if got := h.rebuySnapshotPrice(t, orderID, productID); got != 100 {
		t.Fatalf("order item price_snapshot = %d, want 100", got)
	}
}

// contract: B5
func TestSpecOrderRebuyB5_RepeatedCallsAccumulateIntoOneCartRow(t *testing.T) {
	h := NewHarness(t, testDB)
	h.RegisterBuyer("code-rebuy-b5", "rebuy-b5-openid")
	token, user := h.BuyerLogin("code-rebuy-b5")
	userID := readString(t, user, "id")
	productID := h.SeedProduct("Rebuy B5 Widget", 100, 10, "on_sale")
	orderID := h.seedRebuyOrder(t, userID, rebuyOrderNo(), "paid", []rebuySeedItem{
		{ProductID: productID, PriceSnapshot: 100, Quantity: 2},
	})
	userUUID, err := uid.ParseCanonical(userID)
	if err != nil {
		t.Fatalf("parse buyer id: %v", err)
	}
	productUUID, err := uid.ParseCanonical(productID)
	if err != nil {
		t.Fatalf("parse product id: %v", err)
	}

	for call := 1; call <= 2; call++ {
		resp := h.BuyerDo(token, http.MethodPost, "/api/v1/orders/"+orderID+"/rebuy", nil, nil)
		env, _ := h.Decode(resp)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("rebuy call %d status = %d body=%s, want 200", call, resp.StatusCode, env.Message)
		}
	}
	assertCartRow(t, h.DB, userUUID, productUUID, 1, 4)
}

// contract: B6
// contract: B8
func TestSpecOrderRebuyB6_B8_OffSaleSkippedWithoutBlockingOnSale(t *testing.T) {
	h := NewHarness(t, testDB)
	h.RegisterBuyer("code-rebuy-b6", "rebuy-b6-openid")
	token, user := h.BuyerLogin("code-rebuy-b6")
	userID := readString(t, user, "id")
	onSale := h.SeedProduct("Rebuy B6 On Sale", 100, 10, "on_sale")
	offSale := h.SeedProduct("Rebuy B6 Off Sale", 100, 10, "off_sale")
	orderID := h.seedRebuyOrder(t, userID, rebuyOrderNo(), "paid", []rebuySeedItem{
		{ProductID: onSale, PriceSnapshot: 100, Quantity: 2},
		{ProductID: offSale, PriceSnapshot: 100, Quantity: 3},
	})

	resp := h.BuyerDo(token, http.MethodPost, "/api/v1/orders/"+orderID+"/rebuy", nil, nil)
	env, _ := h.Decode(resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rebuy status = %d body=%s, want 200", resp.StatusCode, env.Message)
	}
	data := jsonMap(t, env.Data)
	added := rebuyList(t, data, "added")
	if len(added) != 1 || readString(t, added[0], "product_id") != onSale {
		t.Fatalf("added = %v, want only %s", added, onSale)
	}
	skipped := rebuyList(t, data, "skipped")
	if got := rebuySkippedReason(t, skipped, offSale); got != string(domorder.RebuySkipOffSale) {
		t.Fatalf("off-sale skip reason = %s, want off_sale", got)
	}
	userUUID, _ := uid.ParseCanonical(userID)
	onSaleUUID, _ := uid.ParseCanonical(onSale)
	offSaleUUID, _ := uid.ParseCanonical(offSale)
	assertCartRow(t, h.DB, userUUID, onSaleUUID, 1, 2)
	assertCartRow(t, h.DB, userUUID, offSaleUUID, 0, 0)
}

type stubRebuyOrders struct {
	order *database.Order
	err   error
}

func (s stubRebuyOrders) GetByUser(context.Context, uid.ID, uid.ID) (*database.Order, error) {
	return s.order, s.err
}

type stubRebuyProducts struct {
	products map[uid.ID]database.Product
	missing  map[uid.ID]bool
}

func (s stubRebuyProducts) GetByID(_ context.Context, id uid.ID) (database.Product, error) {
	if s.missing[id] {
		return database.Product{}, product.ErrProductNotFound
	}
	return s.products[id], nil
}

type stubRebuyCart struct {
	calls []uid.ID
}

func (s *stubRebuyCart) Add(_ context.Context, _ uid.ID, productID uid.ID, quantity int32) (cart.CartItemView, error) {
	s.calls = append(s.calls, productID)
	return cart.CartItemView{ProductID: productID, Quantity: quantity}, nil
}

// contract: B7
func TestSpecOrderRebuyB7_DeletedProductSkipped(t *testing.T) {
	userID := uid.New()
	orderID := uid.New()
	missing := uid.New()
	present := uid.New()
	adder := &stubRebuyCart{}
	usecase, err := apporder.NewRebuyUsecase(apporder.RebuyUsecaseDeps{
		Orders: stubRebuyOrders{order: &database.Order{
			ID:     orderID,
			UserID: userID,
			Items: []database.OrderItem{
				{ProductID: missing, Quantity: 1},
				{ProductID: present, Quantity: 2},
			},
		}},
		Products: stubRebuyProducts{
			products: map[uid.ID]database.Product{
				present: {ID: present, PricePoints: 100, Status: product.StatusOnSale},
			},
			missing: map[uid.ID]bool{missing: true},
		},
		Cart: adder,
	})
	if err != nil {
		t.Fatalf("new rebuy usecase: %v", err)
	}

	result, err := usecase.Execute(context.Background(), userID, orderID)
	if err != nil {
		t.Fatalf("execute rebuy: %v", err)
	}
	if len(result.Added) != 1 || result.Added[0].ProductID != present {
		t.Fatalf("added = %+v, want only %s", result.Added, present)
	}
	if len(result.Skipped) != 1 || result.Skipped[0].ProductID != missing {
		t.Fatalf("skipped = %+v, want only %s", result.Skipped, missing)
	}
	if result.Skipped[0].Reason != domorder.RebuySkipProductNotFound {
		t.Fatalf("skip reason = %s, want product_not_found", result.Skipped[0].Reason)
	}
	if len(adder.calls) != 1 || adder.calls[0] != present {
		t.Fatalf("cart calls = %v, want only %s", adder.calls, present)
	}
}
