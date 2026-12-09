# Sprint Contract: order-rebuy
Source: specs/order-rebuy/spec.md
Status: APPROVED

## Behavioral Changes

- [x] B1 [ADDED]: 仅本人订单可整单再购 / 本人订单再购成功
- [x] B2 [ADDED]: 仅本人订单可整单再购 / 他人订单
- [x] B3 [ADDED]: 仅本人订单可整单再购 / 未登录或订单号非法
- [x] B4 [ADDED]: 按当前积分价加购并累加 / 当前价覆盖快照价
- [x] B5 [ADDED]: 按当前积分价加购并累加 / 重复调用
- [x] B6 [ADDED]: 下架或已删除商品跳过 / 下架商品
- [x] B7 [ADDED]: 下架或已删除商品跳过 / 已删除商品
- [x] B8 [ADDED]: 下架或已删除商品跳过 / 跳过不阻塞其它商品
- [x] B9 [ADDED]: 原订单不变 / 再购后订单字段不变

## Quality
- [ ] Q1: 后端全量测试 `go test ./...` 绿
- [ ] Q2: 他人订单 404 且双方购物车、原订单无副作用
- [ ] Q3: 当前价与订单快照价不同时，购物车取当前价、订单快照不变
- [ ] Q4: 重复调用合并到同一购物车行，数量累加且不重复插入
- [ ] Q5: 下架与删除商品分别返回 `off_sale`、`product_not_found`

## Schema Changes
无新增表与字段（orders、order_items、cart_items 现有结构满足）。

## Pass Rule
ALL B* 断言全过 + ALL Q* + lint/test 绿。
