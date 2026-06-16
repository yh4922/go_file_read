# Markdown 完整格式测试 🌿

这份文档覆盖 CommonMark + GFM + Mermaid 的所有主要格式，用于验证预览渲染。

## 标题层级

# 一级标题
## 二级标题
### 三级标题
#### 四级标题
##### 五级标题

## 行内格式

这是**粗体**、这是*斜体*、这是***粗斜体***、这是`行内代码`、这是~~删除线~~、这是<u>下划线</u>（HTML）。

支持组合：**粗体里的 *斜体* 和 `代码`**。

## 链接与图片

- 行内链接：[GitHub](https://github.com)
- 带标题的链接：[Google](https://google.com "搜索引擎")
- 自动链接：<https://example.com>
- 邮箱链接：<user@example.com>
- 引用式链接：[参考链接][ref]

[ref]: https://commonmark.org "CommonMark 规范"

## 列表

### 无序列表

- 第一项
- 第二项
  - 嵌套项 A
  - 嵌套项 B
    - 更深层嵌套
- 第三项

### 有序列表

1. 第一步
2. 第二步
   1. 子步骤 2.1
   2. 子步骤 2.2
3. 第三步

### 任务列表（GFM）

- [x] 已完成的任务
- [x] 启用 GFM 扩展
- [x] 表格渲染
- [ ] 未完成的任务
- [ ] 待办事项

## 引用

> 这是一段引用。
>
> 引用可以包含多个段落。
>
> > 嵌套引用。
>
> 引用里也能有 **格式** 和 `代码`。

## 表格（GFM）

### 基本表格

| 名称 | 类型 | 描述 | 价格 |
|---|---|---|---:|
| 苹果 | 水果 | 红色，甜 | ¥5 |
| 香蕉 | 水果 | 黄色，软 | ¥3 |
| 咖啡 | 饮品 | 提神 | ¥25 |
| 笔记本 | 文具 | 记录 | ¥12 |

### 对齐表格

| 左对齐 | 居中对齐 | 右对齐 |
|:---|:---:|---:|
| 左 | 中 | 右 |
| LLLLL | CCCCC | RRRRR |
| 短 | 短 | 短 |

## 代码块

### Go 代码

```go
package main

import "fmt"

func main() {
    nums := []int{1, 2, 3, 4, 5}
    sum := 0
    for _, n := range nums {
        sum += n
    }
    fmt.Printf("sum = %d\n", sum)
}
```

### JSON 代码

```json
{
  "name": "preview-service",
  "version": "1.0.0",
  "features": ["markdown", "mermaid", "monaco"],
  "enabled": true
}
```

### Bash 代码

```bash
#!/bin/bash
echo "Hello, World!"
for i in {1..5}; do
    echo "Iteration $i"
done
```

### 纯文本（无语言）

```
这是一个没有指定语言的代码块。
保留原始格式和缩进。
    缩进的行
```

## 分隔线

---

上面的内容和下面的内容被分隔线隔开。

## Mermaid 图表

### 流程图（Flowchart）

```mermaid
flowchart TD
    A[开始] --> B{是否登录?}
    B -->|是| C[加载用户数据]
    B -->|否| D[跳转登录页]
    D --> E[输入凭据]
    E --> F{验证成功?}
    F -->|是| C
    F -->|否| D
    C --> G[渲染主页]
    G --> H[结束]
```

### 时序图（Sequence Diagram）

```mermaid
sequenceDiagram
    participant U as 用户
    participant F as 前端
    participant B as 后端
    participant D as 数据库
    U->>F: 点击登录
    F->>B: POST /api/login
    B->>D: 查询用户
    D-->>B: 返回用户记录
    B->>B: 校验密码
    B-->>F: 返回 Token
    F-->>U: 跳转主页
```

### 甘特图（Gantt）

```mermaid
gantt
    title 项目开发计划
    dateFormat YYYY-MM-DD
    section 设计阶段
    需求分析     :a1, 2026-01-01, 7d
    原型设计     :a2, after a1, 5d
    section 开发阶段
    后端开发     :a3, 2026-01-13, 14d
    前端开发     :a4, 2026-01-13, 10d
    section 测试上线
    集成测试     :a5, 2026-02-10, 5d
    部署上线     :a6, after a5, 2d
```

### 饼图（Pie）

```mermaid
pie title 浏览器市场份额
    "Chrome" : 65
    "Safari" : 18
    "Edge" : 7
    "Firefox" : 5
    "其他" : 5
```

### 类图（Class Diagram）

```mermaid
classDiagram
    class Animal {
        +String name
        +int age
        +makeSound() void
    }
    class Dog {
        +fetch() void
    }
    class Cat {
        +purr() void
    }
    Animal <|-- Dog
    Animal <|-- Cat
```

### 状态图（State Diagram）

```mermaid
stateDiagram-v2
    [*] --> 待审核
    待审核 --> 已发布 : 审核通过
    待审核 --> 已拒绝 : 审核失败
    已发布 --> 已归档 : 手动归档
    已拒绝 --> 待审核 : 重新提交
    已归档 --> [*]
```

## 定义列表

苹果
:   一种红色的水果。

香蕉
:   一种黄色的水果。
:   富含钾元素。

咖啡
:   一种提神的饮品。

## HTML 内联（有限支持）

<details>
<summary>点击展开详情</summary>

这是一个可折叠的区块（使用 HTML `<details>` 标签）。

- 隐藏的内容
- 默认收起

</details>

<kbd>Ctrl</kbd> + <kbd>C</kbd> 复制，<kbd>Ctrl</kbd> + <kbd>V</kbd> 粘贴。

## 脚注

这段话有一个脚注[^1]，还有另一个脚注[^longnote]。

[^1]: 这是一个简单的脚注。
[^longnote]: 这是一个包含多段的脚注。

    后续段落需要缩进。

## 数学公式（占位）

行内公式 $E = mc^2$，块级公式：

$$
\int_{a}^{b} f(x)\,dx = F(b) - F(a)
$$

> 注：数学公式渲染需要 KaTeX/MathJax，当前未集成，会原样显示。

## 转义字符

\*这不是斜体\*，\`这不是代码\`，\#这不是标题。

## 结语

如果你能看到以上所有格式正确渲染（表格、任务列表、删除线、Mermaid 图表、代码高亮），说明 Markdown 渲染完整可用。
