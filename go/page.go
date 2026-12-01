package main

import (
	"html/template"
	"net/http"
	"strconv"
)

var pageTmpl = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Calculator</title>
<style>
  body { font-family: system-ui, sans-serif; background: #f4f5f7; margin: 0; padding: 48px; }
  main { max-width: 420px; margin: 0 auto; background: #fff; border-radius: 8px; padding: 32px; box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1); }
  h1 { margin-top: 0; font-size: 24px; }
  form { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; align-items: end; }
  label { margin: 0; font-size: 14px; color: #333; }
  input, select { display: block; width: 100%; box-sizing: border-box; margin-top: 4px; padding: 8px; font-size: 16px; }
  .submit { font-size: 18px; padding: 12px 24px; background: #15803d; color: #fff; border: none; border-radius: 4px; cursor: pointer; grid-column: 1 / -1; justify-self: center; }
  .result { margin-top: 24px; font-size: 20px; }
  .error { margin-top: 24px; color: #b91c1c; }
</style>
</head>
<body>
<main>
  <h1>Calculator</h1>
  <form method="get" action="/">
    <label>First number <input name="a" value="{{.A}}" inputmode="decimal"></label>
    <label>Operation
      <select name="op">
        {{range .Ops}}<option value="{{.Value}}"{{if .Selected}} selected{{end}}>{{.Label}}</option>{{end}}
      </select>
    </label>
    <label>Second number <input name="b" value="{{.B}}" inputmode="decimal"></label>
    <button class="submit" type="submit">Calculate</button>
  </form>
  {{if .Error}}<p class="error">{{.Error}}</p>{{end}}
  {{if .Result}}<p class="result">Result: <strong>{{.Result}}</strong></p>{{end}}
</main>
</body>
</html>
`))

type option struct {
	Value, Label string
	Selected     bool
}

func page(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	data := struct {
		A, B, Result, Error string
		Ops                 []option
	}{A: q.Get("a"), B: q.Get("b")}
	op := q.Get("op")
	for _, o := range []option{{"add", "+", false}, {"sub", "−", false}, {"mul", "×", false}, {"div", "÷", false}} {
		o.Selected = o.Value == op
		data.Ops = append(data.Ops, o)
	}
	status := http.StatusOK
	if data.A != "" || data.B != "" {
		x, errA := strconv.ParseFloat(data.A, 64)
		y, errB := strconv.ParseFloat(data.B, 64)
		var v float64
		switch {
		case errA != nil:
			data.Error = "first number is not a number"
		case errB != nil:
			data.Error = "second number is not a number"
		case op == "add":
			v = x + y
		case op == "sub":
			v = x - y
		case op == "mul":
			v = x * y
		case op == "div" && y == 0:
			data.Error = "division by zero"
		case op == "div":
			v = x / y
		default:
			data.Error = "unknown operation"
		}
		if data.Error != "" {
			status = http.StatusBadRequest
		} else {
			data.Result = strconv.FormatFloat(v, 'g', -1, 64)
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	pageTmpl.Execute(w, data)
}
