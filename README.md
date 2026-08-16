# dq-pipeline

多源异构数据质量评估与清洗 Pipeline（CLI）。

读取一份带表头的 CSV/TSV 数据，按规则做质量评估（生成质量报告），并可选产出清洗后的数据。

## 用法

```
dq-pipeline -input data.csv [-delim ,] [-rules rules.json] [-out cleaned.csv] [-report -] [-drop] [-trim]
```

- `-input`  输入文件，`-` 表示标准输入
- `-delim`  字段分隔符，默认 `,`
- `-rules`  质量规则 JSON（见下）；缺省则不做规则评估
- `-out`    写出清洗后数据到该路径
- `-report` 质量报告输出，`-` 表示标准输出
- `-drop`   丢弃命中任意 critical 规则的行
- `-trim`   清洗输出做首尾空白裁剪（默认开）

## 规则 JSON

```json
[
  {"column":"name","kind":"notnull","critical":true},
  {"column":"age","kind":"range","min":0,"max":120},
  {"column":"email","kind":"regex","pattern":"^[^@]+@[^@]+$"},
  {"column":"id","kind":"unique"}
]
```

支持 `notnull` / `range` / `regex` / `unique` 四类规则；`critical:true` 的行在 `-drop` 时会被丢弃。
