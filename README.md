## Replacer

A command-line tool to replace text in a source file based on a CSV translation table.

### Example

translation.csv
```csv
hello,こんにちは
world,世界
```

source.txt
```text
This is a hello world example.
```

output.txt
```text
This is a こんにちは 世界 example.
```

### Usage

```bash
go run main.go -s source.txt -t translations.csv -o output.txt
```

Required flags:
- `-s, --source`: Path to the source file.
- `-t, --translation`: Path to the CSV file with translations.
Optional flag:
- `-o, --output`: Path to the output file (default: output.txt).

Help:
```bash
go run main.go -h
```

### Contributing

Contributions are welcome! Please open an issue or submit a pull request.

### LICENSE

This project is open-sourced software licensed under the MIT license. See the [LICENSE](LICENSE) file for details.



