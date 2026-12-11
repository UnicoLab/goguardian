# GoGuardian

Give your project rules about its files, folders and code. Run a check from the terminal or open Studio to try a rule on the files in front of you.

## Install

In a Python 3.11+ virtual environment, run:

```sh
python -m pip install goguardian
```

With uv, use `uv tool install goguardian` for a standalone command or `uv add --dev goguardian` to pin it in your project. Each wheel includes the native Go executable. Both `guardgo` and `goguardian` launch it.

## Try a rule

1. In your project folder, run `guardgo studio`.
2. Choose **Set up a rule → Require a file**. Enter `CONTRIBUTING.md` and run the test.
3. If the file is missing, create it in your editor and test again. **Use for this project** saves the rule in `.guardgo.json`. Your teammates can now run `guardgo check` to apply it.

The wheels support Linux x86-64 and ARM64, macOS 13+ on Apple silicon and Intel, and Windows x64.

[Installation guide](https://unicolab.github.io/goguardian/latest/docs/start/installation/) · [Try the browser demo](https://unicolab.github.io/goguardian/latest/demo/policy-studio.html) · [Contribute on GitHub](https://github.com/UnicoLab/goguardian)
