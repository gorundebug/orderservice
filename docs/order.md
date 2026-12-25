# Pipeline: order

```mermaid
flowchart LR
  s78["Convert Order
Order"]
  s79["Map Order Item Result To Order State
OrderState"]
  s80["MapToOrderProcessed
OrderProcessed"]
  s81["Map to Order State
OrderState"]
  s82(("Merge Results"))
  s83(["Process Order
Order"])
  s84[\"Process Order Item
OrderItemResult"/]
  s85[/"ProcessOrderItemError
OrderState"/]
  s86["Process Order Items
OrderItem"]
  s87[\"Publish Order Processed
OrderProcessed"/]
  s88["Soft Deadline"]
  s89["Split Order Result"]
  s90["Split Pipeline"]
  s83 --> s78
  s84 --> s79
  s89 --> s80
  s88 --> s81
  s81 --> s82
  s79 --> s82
  s85 --> s82
  s89 --> s83
  s86 --> s84
  s84 --> s85
  s90 --> s86
  s80 --> s87
  s90 --> s88
  s82 --> s89
  s78 --> s90
```
