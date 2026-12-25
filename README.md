# regex

Regular expressions for Foundation programs, in the syntax of
[RE2](https://github.com/google/re2/wiki/Syntax) that Go shares.

A search takes time in proportion to the text, whatever the expression. There is none that makes it
hang, so expressions and texts from strangers are safe. That leaves out references to earlier groups
and looking ahead.

- `Compile` reads an expression. An error tells the byte at which it goes wrong.
- `IsMatch` answers whether it matches anywhere. `Find` and `FindFrom` return the first match,
  `FindAll` lists them and `Each` visits them.
- A `Match` has the `Text`, `Start` and `End` of the whole, and `Group` and `Span` of each group.
  `Named` returns a group by name.
- `Replace` puts a text in place of every match, with `$1` or `${name}` for groups, and
  `ReplaceWith` asks a function. `Split` cuts a text at every match.
- `Escape` makes an expression that matches a text as it is written.

Texts are read as Unicode: `.` takes one code point, `(?i)` knows every script and `\p{Greek}` or
`\p{Lu}` name scripts and categories. Long names such as `\p{Uppercase_Letter}` and
`\p{Script=Greek}` work too. `\d`, `\s`, `\w` and `\b` are about ASCII, as in RE2.

## Use

```
dependency regex ^0.1.0 registry foundation
```

```foundation
import regex

fn italianDate(value String) Result<String, String> {
    const date = regex.Compile("(\\d{4})-(\\d\\d)-(\\d\\d)") else reason {
        return .Err(reason)
    }
    .Ok(date.Replace(value, "$3/$2/$1"))
}
```

`go run .` in `gen/` prints the test vectors: more than ten thousand searches, most of them with
random expressions, and what Go's `regexp` finds.

## License

MIT OR Apache-2.0.
