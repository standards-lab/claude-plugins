---
type: regex
target: trace
match: count:1
flags: gm
---
^\{"type":"assistant","message":\{(?:(?!"content":\[)[^\n])*"content":\[\{"type":"text"[^\n]*"parent_tool_use_id":null
