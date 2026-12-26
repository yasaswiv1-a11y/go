# Go practice notes

- A struct groups related fields into one type. Methods attach behavior to a type.
- An interface describes methods a value must provide. Go types satisfy interfaces implicitly.
- A slice is a flexible sequence built on an array. Use `append` to add items.
- A map stores values by keys, for example `map[string]int` for word counts.
- Functions can return values and errors. Check errors and wrap them with `fmt.Errorf` and `%w` when adding context.
- `encoding/json` converts Go values to JSON and JSON into Go values. Struct tags such as `json:"name"` control field names.
