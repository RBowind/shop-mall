package order

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"shop-mall/backend/internal/cart"
	"shop-mall/backend/internal/middleware"
	"shop-mall/backend/internal/platform/uid"
	"shop-mall/backend/internal/product"

	"github.com/gin-gonic/gin"
)

type rebuyHandlerStub struct {
	result RebuyResult
	err    error
}

func (s rebuyHandlerStub) Execute(context.Context, uid.ID, uid.ID) (RebuyResult, error) {
	return s.result, s.err
}

func newRebuyHandlerRouter(handler *OrderHandler, userID uid.ID) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/orders/:orderId/rebuy", func(c *gin.Context) {
		c.Set(middleware.BuyerSubjectKey, "buyer:"+userID.String())
		handler.RebuyOrder(c)
	})
	return router
}

func TestRebuyOrderHandlerProjectsAddedAndSkipped(t *testing.T) {
	userID := uid.New()
	orderID := uid.New()
	addedID := uid.New()
	skippedID := uid.New()
	handler := &OrderHandler{rebuy: rebuyHandlerStub{result: RebuyResult{
		OrderID: orderID,
		Added: []cart.CartItemView{{
			ID:        addedID,
			ProductID: addedID,
			Quantity:  2,
			Product: product.ProductView{
				ID: addedID, Name: "current product", PricePoints: 250, Stock: 9, Status: product.StatusOnSale,
			},
		}},
		Skipped: []RebuySkippedItem{{ProductID: skippedID, Reason: RebuySkipOffSale}},
	}}}
	router := newRebuyHandlerRouter(handler, userID)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders/"+orderID.String()+"/rebuy", nil)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			OrderID string `json:"order_id"`
			Added   []struct {
				ProductID string `json:"product_id"`
				Quantity  int32  `json:"quantity"`
				Product   struct {
					PricePoints string `json:"price_points"`
				} `json:"product"`
			} `json:"added"`
			Skipped []struct {
				ProductID string `json:"product_id"`
				Reason    string `json:"reason"`
			} `json:"skipped"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if envelope.Code != 0 {
		t.Fatalf("business code = %d, want 0", envelope.Code)
	}
	if envelope.Data.OrderID != orderID.String() {
		t.Fatalf("order_id = %s, want %s", envelope.Data.OrderID, orderID)
	}
	if len(envelope.Data.Added) != 1 {
		t.Fatalf("added = %d, want 1", len(envelope.Data.Added))
	}
	if envelope.Data.Added[0].ProductID != addedID.String() || envelope.Data.Added[0].Quantity != 2 {
		t.Fatalf("added = %+v, want %s x2", envelope.Data.Added[0], addedID)
	}
	if envelope.Data.Added[0].Product.PricePoints != "250" {
		t.Fatalf("added price_points = %s, want 250", envelope.Data.Added[0].Product.PricePoints)
	}
	if len(envelope.Data.Skipped) != 1 || envelope.Data.Skipped[0].Reason != string(RebuySkipOffSale) {
		t.Fatalf("skipped = %+v, want one off_sale", envelope.Data.Skipped)
	}
}

func TestRebuyOrderHandlerMapsOwnershipAndBadID(t *testing.T) {
	userID := uid.New()
	orderID := uid.New()
	handler := &OrderHandler{rebuy: rebuyHandlerStub{err: ErrOrderNotFound}}
	router := newRebuyHandlerRouter(handler, userID)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders/"+orderID.String()+"/rebuy", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing order status = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/orders/not-a-uuid/rebuy", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid order id status = %d, want 400", rec.Code)
	}
}
