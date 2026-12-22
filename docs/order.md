# Pipeline: order

```mermaid
flowchart LR
  subgraph ext[" "]
    style ext fill:#f5f5f5,stroke:#bbb,stroke-dasharray:4
    s78[/"ProcessOrderItemError
OrderState"/]
  end
  s79["Convert Order
Order"]
  s80["Map Order Item Result To Order State
OrderState"]
  s81["MapToOrderProcessed
OrderProcessed"]
  s82["Map to Order State
OrderState"]
  s83(("Merge Results"))
  s84(["Process Order
Order"])
  s85[\"Process Order Item
OrderItemResult"/]
  s86["Process Order Items
OrderItem"]
  s87[\"Publish Order Processed
OrderProcessed"/]
  s88["Soft Deadline"]
  s89["Split Order Result"]
  s90["Split Pipeline"]
  s84 --> s79
  s85 --> s80
  s89 --> s81
  s88 --> s82
  s82 --> s83
  s80 --> s83
  s78 -.-> s83
  s89 --> s84
  s86 --> s85
  s90 --> s86
  s81 --> s87
  s90 --> s88
  s83 --> s89
  s79 --> s90
```
