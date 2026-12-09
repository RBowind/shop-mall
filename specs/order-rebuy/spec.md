# 整单再购

> 买家在历史订单上把整单商品重新加入购物车；加购数量取订单快照，价格取商品当前积分价，原订单不变。

## Elaborates

- techspec: `docs/tech-specs/shop-mall-tech-spec.md` §2；`docs/tech-specs/interfaces.md` 买家域端点；`docs/tech-specs/data-model.md` cart_items、order_items
- prd: US-409、FR-25

## Requirements

### Requirement: 仅本人订单可整单再购

The system SHALL 只允许登录买家对自己的订单发起整单再购；他人订单与不存在的订单都返回 404。

#### Scenario: 本人订单再购成功

- **WHEN** 买家对本人订单请求 `POST /api/v1/orders/{orderId}/rebuy`
- **THEN** 响应 200，`added` 按订单快照的 `product_id` 与数量返回加购后的购物车行

#### Scenario: 他人订单

- **WHEN** orderId 不属于当前买家
- **THEN** 响应 404，目标订单、双方购物车均不变

#### Scenario: 未登录或订单号非法

- **WHEN** 请求没有有效买家 JWT，或 orderId 不是合法标识
- **THEN** 分别响应 401 / 400，购物车不变


### Requirement: 按当前积分价加购并累加

The system SHALL 按订单商品快照的商品与数量加购，购物车行使用商品当前积分价；重复调用按同一商品合并数量的规则累加。

#### Scenario: 当前价覆盖快照价

- **WHEN** 订单商品快照价与商品当前积分价不同时发起再购
- **THEN** 购物车行的价格取当前积分价，订单明细的 `price_snapshot` 保持不变

#### Scenario: 重复调用

- **WHEN** 同一订单连续发起两次再购
- **THEN** 同一商品在购物车中只有一行，数量为两次加购之和；原订单不变


### Requirement: 下架或已删除商品跳过

The system SHALL 跳过已下架或已删除的商品，在响应的 `skipped` 中返回商品与原因；其余商品照常加购。

#### Scenario: 下架商品

- **WHEN** 订单包含在售与已下架商品
- **THEN** 在售商品进入 `added`，已下架商品进入 `skipped` 且原因为 `off_sale`，购物车只加在售商品

#### Scenario: 已删除商品

- **WHEN** 订单明细的 product_id 已查不到商品
- **THEN** 该商品进入 `skipped` 且原因为 `product_not_found`，不产生购物车行

#### Scenario: 跳过不阻塞其它商品

- **WHEN** 订单同时包含可加购与需跳过的商品
- **THEN** 可加购商品全部加购成功，响应仍为 200


### Requirement: 原订单不变

The system SHALL 在再购过程中只读取订单，不修改订单状态、支付、退款与快照字段。

#### Scenario: 再购后订单字段不变

- **WHEN** 再购成功
- **THEN** 订单状态、实付积分、支付时间、退款字段与明细快照均与调用前一致


## Coverage Gaps

- 商品在状态检查与加购之间被删除或下架时的并发结果未定义；当前以加购调用结果为准。
- 累加数量超过 int32 上限时返回 422；spec 未单独定义该错误码。
