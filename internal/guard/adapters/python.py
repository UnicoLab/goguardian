"""Trusted parser: JSON input, no imports from target project."""
import ast
import hashlib
import json
import sys


def shape(node: ast.AST) -> str:
    """Normalize identifiers and literal values, retaining control/data shape."""
    class Normalize(ast.NodeTransformer):
        def visit_Name(self, node):
            node.id = "_"
            return node

        def visit_arg(self, node):
            node.arg = "_"
            return self.generic_visit(node)

        def visit_Constant(self, node):
            node.value = type(node.value).__name__
            return node

        def visit_FunctionDef(self, node):
            node.name = "_"
            return self.generic_visit(node)

        visit_AsyncFunctionDef = visit_FunctionDef

    clone = ast.parse(ast.unparse(node))
    return hashlib.sha256(ast.dump(Normalize().visit(clone), include_attributes=False).encode()).hexdigest()


def framework_usages(tree: ast.Module) -> list[dict]:
    """Resolve direct module-level imports, conservatively rejecting shadowing.

    This is syntax evidence, not data flow analysis. Nested imports, assigned
    aliases, dynamic attributes and names with competing bindings are not credited.
    """
    bindings: dict[str, tuple[str, str]] = {}
    ambiguous: set[str] = set()
    top_imports = {id(node) for node in tree.body if isinstance(node, (ast.Import, ast.ImportFrom))}

    def bind(name: str, module: str, member: str = "") -> None:
        if name in bindings and bindings[name] != (module, member):
            ambiguous.add(name)
        bindings[name] = (module, member)

    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            for item in node.names:
                name = item.asname or item.name.split(".")[0]
                if id(node) in top_imports:
                    bind(name, item.name if item.asname else name)
                else:
                    ambiguous.add(name)
        elif isinstance(node, ast.ImportFrom):
            for item in node.names:
                name = item.asname or item.name
                if item.name == "*":
                    # Wildcard imports may replace arbitrary imported bindings.
                    return []
                if id(node) in top_imports:
                    bind(name, "." * node.level + (node.module or ""), item.name)
                else:
                    ambiguous.add(name)
        elif isinstance(node, ast.Name) and isinstance(node.ctx, (ast.Store, ast.Del)):
            ambiguous.add(node.id)
        elif isinstance(node, ast.arg):
            ambiguous.add(node.arg)
        elif isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            ambiguous.add(node.name)
        elif isinstance(node, (ast.ExceptHandler, ast.MatchAs, ast.MatchStar)) and node.name:
            ambiguous.add(node.name)
        elif isinstance(node, ast.MatchMapping) and node.rest:
            ambiguous.add(node.rest)

    def resolve(expr: ast.AST) -> tuple[str, str] | None:
        parts = []
        while isinstance(expr, ast.Attribute):
            parts.append(expr.attr)
            expr = expr.value
        if not isinstance(expr, ast.Name) or expr.id in ambiguous:
            return None
        if expr.id not in bindings:
            if expr.id == "print" and not parts:
                return "<builtin>", "print"
            return None
        module, member = bindings[expr.id]
        if member:
            parts.append(member)
        return module, ".".join(reversed(parts))

    result = []
    for node in ast.walk(tree):
        targets = []
        if isinstance(node, ast.Call):
            targets.append(node.func)
        elif isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            # Bare decorators are applied as calls; parenthesized ones are
            # already visited as Call nodes.
            targets.extend(d for d in node.decorator_list if not isinstance(d, ast.Call))
        for target in targets:
            resolved = resolve(target)
            if resolved and resolved[1]:
                result.append({"kind": "call", "module": resolved[0], "member": resolved[1], "line": target.lineno})
    return result


def analyze(source: str) -> dict:
    tree = ast.parse(source)
    imports, symbols = [], []
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            imports.extend({"specifier": item.name, "line": node.lineno} for item in node.names)
        elif isinstance(node, ast.ImportFrom):
            prefix = "." * node.level + (node.module or "")
            for item in node.names:
                imports.append({"specifier": prefix, "member": item.name, "line": node.lineno})
        elif isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            count = sum(1 for _ in ast.walk(node))
            branches = sum(isinstance(n, (ast.If, ast.For, ast.AsyncFor, ast.While, ast.IfExp, ast.ExceptHandler, ast.comprehension, ast.match_case)) for n in ast.walk(node))
            branches += sum(len(n.values) - 1 for n in ast.walk(node) if isinstance(n, ast.BoolOp))
            symbols.append({"name": node.name, "kind": "class" if isinstance(node, ast.ClassDef) else "function", "line": node.lineno, "end_line": node.end_lineno, "complexity": 1 + branches, "nodes": count, "shape": shape(node)})
        elif isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id == "__import__":
            if node.args and isinstance(node.args[0], ast.Constant) and isinstance(node.args[0].value, str):
                imports.append({"specifier": node.args[0].value, "line": node.lineno})
            else:
                imports.append({"specifier": "<dynamic>", "line": node.lineno})
        elif isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute) and node.func.attr == "import_module":
            imports.append({"specifier": node.args[0].value if node.args and isinstance(node.args[0], ast.Constant) and isinstance(node.args[0].value, str) else "<dynamic>", "line": node.lineno})
    return {"imports": imports, "symbols": symbols, "usages": framework_usages(tree)}


def main() -> None:
    for line in sys.stdin:
        try:
            request = json.loads(line)
            result = analyze(request["source"])
        except Exception as error:
            result = {"error": str(error)}
        print(json.dumps(result), flush=True)


if __name__ == "__main__":
    main()
