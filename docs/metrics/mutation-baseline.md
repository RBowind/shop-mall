# 变异夜跑基线（自动维护，勿手改）

> 由 `mutation-nightly.yml` 每天 02:30 更新（GMT+8）。
> 口径：Test efficacy = 被杀死/超时变异体 ÷ 全部有效变异体；Mutator coverage = 被测试覆盖到的变异点比例。
> 用法：趋势掉点或夜跑标红 → 看对应 run 的 artifact 原始日志，按下方分布表找漏网位置补测试。

## 趋势

| 日期 (GMT+8) | Efficacy | Coverage | Killed | Lived | Not covered | 用时 | vs 前夜 |
|---|---|---|---|---|---|---|---|
| 2026-09-08 08:32 | 77.60% | 84.13% | 1164 | 336 | 283 | 2 hours 47 minutes | 首晚基线 |
| 2026-09-09 07:47 | 77.60% | 84.13% | 1164 | 336 | 283 | 2 hours 25 minutes | −0.00pt |
| 2026-09-10 07:35 | 77.60% | 84.13% | 1164 | 336 | 283 | 2 hours 28 minutes | −0.00pt |
| 2026-09-11 07:38 | 77.47% | 84.13% | 1162 | 338 | 283 | 2 hours 31 minutes | −0.13pt |
| 2026-09-12 07:48 | 77.53% | 84.13% | 1163 | 337 | 283 | 2 hours 36 minutes | +0.06pt |
| 2026-09-13 07:05 | 77.53% | 84.13% | 1163 | 337 | 283 | 2 hours 15 minutes | −0.00pt |
| 2026-09-14 07:38 | 77.60% | 84.13% | 1164 | 336 | 283 | 2 hours 34 minutes | +0.07pt |
| 2026-09-15 08:34 | 77.60% | 84.13% | 1164 | 336 | 283 | 2 hours 33 minutes | −0.00pt |
| 2026-09-16 08:08 | 77.53% | 84.13% | 1163 | 337 | 283 | 2 hours 28 minutes | −0.07pt |
| 2026-09-17 08:06 | 77.52% | 84.07% | 1162 | 337 | 284 | 2 hours 31 minutes | −0.01pt |
| 2026-09-18 08:31 | 77.60% | 84.13% | 1164 | 336 | 283 | 2 hours 52 minutes | +0.08pt |
| 2026-09-19 07:56 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 46 minutes | +0.55pt |
| 2026-09-20 07:47 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 49 minutes | −0.06pt |
| 2026-09-21 07:50 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 48 minutes | +0.06pt |
| 2026-09-22 08:56 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 45 minutes | −0.00pt |
| 2026-09-23 08:32 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 55 minutes | −0.00pt |
| 2026-09-24 08:01 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 18 minutes | −0.00pt |
| 2026-09-25 08:35 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 51 minutes | −0.06pt |
| 2026-09-26 08:50 | 78.02% | 84.85% | 1232 | 347 | 282 | 3 hours 1 minute | −0.07pt |
| 2026-09-27 08:36 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 9 minutes | +0.13pt |
| 2026-09-28 08:14 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 39 minutes | −0.00pt |
| 2026-09-29 10:23 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 53 minutes | −0.00pt |
| 2026-09-30 09:29 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 54 minutes | −0.06pt |
| 2026-10-01 09:44 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 11 minutes | +0.06pt |
| 2026-10-02 09:47 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 53 minutes | −0.06pt |
| 2026-10-03 09:21 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 51 minutes | +0.06pt |
| 2026-10-04 08:34 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 52 minutes | −0.06pt |
| 2026-10-05 08:15 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 26 minutes | −0.00pt |
| 2026-10-06 11:10 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 52 minutes | −0.00pt |
| 2026-10-07 09:39 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 51 minutes | −0.00pt |
| 2026-10-08 10:15 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 56 minutes | +0.06pt |
| 2026-10-09 10:29 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 55 minutes | −0.06pt |
| 2026-10-10 09:33 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 41 minutes | −0.00pt |
| 2026-10-11 08:48 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 49 minutes | +0.06pt |
| 2026-10-12 09:10 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 51 minutes | −0.00pt |
| 2026-10-13 11:17 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 19 minutes | −0.00pt |
| 2026-10-14 09:58 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 54 minutes | −0.00pt |
| 2026-10-15 08:50 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 54 minutes | −0.00pt |
| 2026-10-16 08:33 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 52 minutes | −0.00pt |
| 2026-10-17 08:25 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 51 minutes | −0.00pt |
| 2026-10-18 07:42 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 49 minutes | −0.06pt |
| 2026-10-19 08:14 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 12 minutes | +0.06pt |
| 2026-10-20 09:19 | 78.02% | 84.85% | 1232 | 347 | 282 | 2 hours 41 minutes | −0.13pt |
| 2026-10-21 08:43 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 52 minutes | +0.07pt |
| 2026-10-22 08:25 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 28 minutes | +0.06pt |
| 2026-10-23 08:36 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 42 minutes | −0.06pt |
| 2026-10-24 08:07 | 78.14% | 84.79% | 1233 | 345 | 283 | 2 hours 29 minutes | +0.05pt |
| 2026-10-25 07:58 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 51 minutes | +0.01pt |
| 2026-10-26 07:54 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 48 minutes | −0.00pt |
| 2026-10-27 10:08 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 13 minutes | −0.06pt |
| 2026-10-28 09:02 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 30 minutes | +0.06pt |
| 2026-10-29 09:53 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 4 minutes | −0.00pt |
| 2026-10-30 09:33 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 35 minutes | −0.00pt |
| 2026-10-31 09:43 | 78.14% | 84.79% | 1233 | 345 | 283 | 3 hours 5 minutes | −0.01pt |
| 2026-11-01 08:24 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 33 minutes | +0.01pt |
| 2026-11-02 09:19 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 59 minutes | −0.00pt |
| 2026-11-03 12:19 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 6 minutes | −0.00pt |
| 2026-11-04 10:12 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 34 minutes | −0.00pt |
| 2026-11-05 10:28 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 33 minutes | −0.06pt |
| 2026-11-06 10:47 | 78.21% | 84.85% | 1235 | 344 | 282 | 2 hours 56 minutes | +0.12pt |
| 2026-11-07 10:27 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 14 seconds | −0.06pt |
| 2026-11-08 08:42 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 28 minutes | −0.06pt |
| 2026-11-09 08:56 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 32 minutes | −0.00pt |
| 2026-11-10 12:47 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 52 seconds | −0.00pt |
| 2026-11-11 10:36 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 54 minutes | +0.06pt |
| 2026-11-12 11:31 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 32 minutes | −0.06pt |
| 2026-11-13 10:39 | 78.15% | 84.85% | 1234 | 345 | 282 | 2 hours 50 minutes | +0.06pt |
| 2026-11-14 10:40 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 51 minutes | −0.06pt |
| 2026-11-15 09:17 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 34 minutes | −0.00pt |
| 2026-11-16 09:40 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 33 minutes | −0.00pt |
| 2026-11-17 13:09 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 9 minutes | +0.06pt |
| 2026-11-18 10:55 | 78.15% | 84.85% | 1234 | 345 | 282 | 1 hour 44 minutes | −0.00pt |
| 2026-11-19 11:43 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 3 seconds | −0.06pt |
| 2026-11-20 11:59 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 8 minutes | −0.00pt |
| 2026-11-21 11:14 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 3 minutes | +0.06pt |
| 2026-11-22 10:37 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 1 minute | −0.06pt |
| 2026-11-23 10:51 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 4 minutes | −0.00pt |
| 2026-11-24 13:42 | 78.15% | 84.85% | 1234 | 345 | 282 | 1 hour 38 minutes | +0.06pt |
| 2026-11-25 12:23 | 78.15% | 84.85% | 1234 | 345 | 282 | 1 hour 38 minutes | −0.00pt |
| 2026-11-26 13:07 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 8 minutes | −0.00pt |
| 2026-11-27 13:00 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 4 minutes | −0.06pt |
| 2026-11-28 12:29 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 51 minutes | −0.00pt |
| 2026-11-29 10:57 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 1 minute | −0.00pt |
| 2026-11-30 11:48 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 7 minutes | +0.06pt |
| 2026-12-01 19:56 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 11 minutes | −0.06pt |
| 2026-12-03 02:27 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 8 minutes | +0.06pt |
| 2026-12-04 06:59 | 78.15% | 84.85% | 1234 | 345 | 282 | 3 hours 6 minutes | −0.00pt |
| 2026-12-05 12:34 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 18 minutes | −0.06pt |
| 2026-12-06 11:09 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 40 minutes | −0.00pt |
| 2026-12-07 10:14 | 78.02% | 84.85% | 1232 | 347 | 282 | 1 hour 42 minutes | −0.07pt |
| 2026-12-08 17:48 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 31 minutes | +0.07pt |
| 2026-12-09 13:34 | 78.09% | 84.85% | 1233 | 346 | 282 | 1 hour 40 minutes | −0.00pt |
| 2026-12-10 17:34 | 78.09% | 84.85% | 1233 | 346 | 282 | 1 hour 43 minutes | −0.00pt |
| 2026-12-11 20:23 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 58 minutes | −0.00pt |
| 2026-12-12 20:17 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 23 minutes | −0.00pt |
| 2026-12-13 17:21 | 78.15% | 84.85% | 1234 | 345 | 282 | 1 hour 38 minutes | +0.06pt |
| 2026-12-14 18:49 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 38 minutes | −0.06pt |
| 2026-12-16 19:57 | 78.09% | 84.85% | 1233 | 346 | 282 | 3 hours 6 minutes | −0.00pt |
| 2026-12-17 11:05 | 78.09% | 84.85% | 1233 | 346 | 282 | 2 hours 32 minutes | −0.00pt |
| 2026-12-18 08:05 | 78.09% | 84.85% | 1233 | 346 | 282 | 1 hour 40 minutes | −0.00pt |

## 最新一晚：存活变异体在哪（按目录，前 15）

| 目录 | Lived | 主要漏网算子 |
|---|---|---|
| internal/admin | 91 | CONDITIONALS_NEGATION ×55, CONDITIONALS_BOUNDARY ×28, ARITHMETIC_BASE ×7 |
| internal/config | 35 | CONDITIONALS_BOUNDARY ×15, CONDITIONALS_NEGATION ×13, ARITHMETIC_BASE ×7 |
| cmd/server | 33 | CONDITIONALS_NEGATION ×32, CONDITIONALS_BOUNDARY ×1 |
| internal/platform/logging | 30 | CONDITIONALS_NEGATION ×14, CONDITIONALS_BOUNDARY ×8, ARITHMETIC_BASE ×7 |
| tests/e2e | 25 | CONDITIONALS_NEGATION ×19, ARITHMETIC_BASE ×4, CONDITIONALS_BOUNDARY ×1 |
| internal/product | 23 | CONDITIONALS_NEGATION ×14, CONDITIONALS_BOUNDARY ×8, ARITHMETIC_BASE ×1 |
| internal/user | 19 | CONDITIONALS_BOUNDARY ×13, CONDITIONALS_NEGATION ×4, ARITHMETIC_BASE ×2 |
| internal/storage | 14 | CONDITIONALS_BOUNDARY ×11, CONDITIONALS_NEGATION ×3 |
| internal/application/order | 13 | CONDITIONALS_NEGATION ×8, CONDITIONALS_BOUNDARY ×5 |
| internal/middleware | 10 | CONDITIONALS_BOUNDARY ×6, CONDITIONALS_NEGATION ×4 |
| internal/application/points | 7 | CONDITIONALS_NEGATION ×4, CONDITIONALS_BOUNDARY ×3 |
| internal/coupon | 7 | CONDITIONALS_BOUNDARY ×5, CONDITIONALS_NEGATION ×2 |
| internal/application/auth | 6 | CONDITIONALS_NEGATION ×3, CONDITIONALS_BOUNDARY ×3 |
| internal/application/refund | 6 | CONDITIONALS_NEGATION ×4, CONDITIONALS_BOUNDARY ×2 |
| internal/cart | 5 | CONDITIONALS_NEGATION ×2, CONDITIONALS_BOUNDARY ×2, ARITHMETIC_BASE ×1 |

## 最新一晚：漏网算子分布

| 算子 | Lived |
|---|---|
| CONDITIONALS_NEGATION | 192 |
| CONDITIONALS_BOUNDARY | 117 |
| ARITHMETIC_BASE | 33 |
| INVERT_NEGATIVES | 3 |
| INCREMENT_DECREMENT | 1 |
