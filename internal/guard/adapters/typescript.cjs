// Trusted parser. Explicit compiler path supplied by operator, never project code.
const ts = require(process.argv[1]);
const readline = require('node:readline');
const crypto = require('node:crypto');
function analyze({path, source}) {
  const file = ts.createSourceFile(path, source, ts.ScriptTarget.Latest, true);
  if (file.parseDiagnostics.length) throw Error(ts.flattenDiagnosticMessageText(file.parseDiagnostics[0].messageText, '\n'));
  const imports = [], symbols = [], usages = [];
  // Bind local declarations with an in-memory compiler host. Never resolve
  // packages, load tsconfig, read target files, or run candidate code.
  const options = {noLib:true,noResolve:true,allowJs:true,jsx:ts.JsxEmit.Preserve,target:ts.ScriptTarget.Latest};
  const host = {getSourceFile:n=>n===path?file:undefined, getDefaultLibFileName:()=>'',
    writeFile:()=>{},getCurrentDirectory:()=>'',getDirectories:()=>[],
    fileExists:n=>n===path,readFile:n=>n===path?source:undefined,
    getCanonicalFileName:n=>n,useCaseSensitiveFileNames:()=>true,getNewLine:()=>"\n"};
  const checker = ts.createProgram([path],options,host).getTypeChecker();
  function imported(expr) {
    const parts=[];
    while (ts.isPropertyAccessExpression(expr)) {parts.unshift(expr.name.text);expr=expr.expression;}
    if (!ts.isIdentifier(expr)) return null;
    const declarations=checker.getSymbolAtLocation(expr)?.declarations || [];
    if(!declarations.length && ['console','fetch','XMLHttpRequest','window','document'].includes(expr.text)) {
      parts.unshift(expr.text);return {module:'<global>',member:parts.join('.')};
    }
    if (declarations.length!==1) return null;
    const d=declarations[0];
    let declaration, member;
    if (ts.isImportSpecifier(d)) {
      if(d.isTypeOnly) return null;
      member=(d.propertyName||d.name).text;declaration=d.parent.parent;
    } else if(ts.isNamespaceImport(d)) {member='';declaration=d.parent;}
    else if(ts.isImportClause(d)) {member='default';declaration=d;}
    else return null;
    if(declaration.isTypeOnly || !ts.isImportDeclaration(declaration.parent)) return null;
    if(member) parts.unshift(member);
    const mod=declaration.parent.moduleSpecifier;
    return ts.isStringLiteral(mod)&&parts.length?{module:mod.text,member:parts.join('.')}:null;
  }
  function usage(kind,expr) {
    const u=imported(expr);if(u) usages.push({...u,kind,line:line(expr.getStart(file))});
  }
  const line = pos => file.getLineAndCharacterOfPosition(pos).line + 1;
  const literal = n => n && (ts.isStringLiteral(n) || ts.isNoSubstitutionTemplateLiteral(n));
  function visit(n) {
    if ((ts.isImportDeclaration(n) || ts.isExportDeclaration(n)) && n.moduleSpecifier && literal(n.moduleSpecifier)) {
      imports.push({specifier:n.moduleSpecifier.text,line:line(n.getStart(file))});
      if(ts.isImportDeclaration(n)&&n.importClause) {
        const clause=n.importClause;
        if(clause.name) usages.push({kind:'import',module:n.moduleSpecifier.text,member:'default',line:line(clause.name.getStart(file))});
        if(clause.namedBindings&&ts.isNamedImports(clause.namedBindings)) for(const item of clause.namedBindings.elements) usages.push({kind:'import',module:n.moduleSpecifier.text,member:(item.propertyName||item.name).text,line:line(item.getStart(file))});
      }
    } else if (ts.isImportEqualsDeclaration(n) && ts.isExternalModuleReference(n.moduleReference) && literal(n.moduleReference.expression)) {
      imports.push({specifier:n.moduleReference.expression.text,line:line(n.getStart(file))});
    } else if (ts.isImportTypeNode(n) && ts.isLiteralTypeNode(n.argument) && literal(n.argument.literal)) {
      imports.push({specifier:n.argument.literal.text,line:line(n.getStart(file))});
    } else if (ts.isCallExpression(n) && (n.expression.kind===ts.SyntaxKind.ImportKeyword || (ts.isIdentifier(n.expression) && n.expression.text==='require'))) {
      imports.push({specifier:literal(n.arguments[0])?n.arguments[0].text:'<dynamic>',line:line(n.getStart(file))});
    }
    if(ts.isCallExpression(n)||ts.isNewExpression(n)) usage('call',n.expression);
    if(ts.isJsxOpeningElement(n)||ts.isJsxSelfClosingElement(n)) {
      if(ts.isIdentifier(n.tagName)&&/^[a-z]/.test(n.tagName.text)) usages.push({kind:'jsx',module:'<intrinsic>',member:n.tagName.text,line:line(n.tagName.getStart(file))});
      else usage('jsx',n.tagName);
    }
    if ((ts.isFunctionLike(n) && n.body) || ts.isClassDeclaration(n)) {
      const name = n.name?.getText(file) || (n.parent && ts.isVariableDeclaration(n.parent) ? n.parent.name.getText(file) : '<anonymous>');
      let nodes=0, complexity=1; const parts=[];
      function normalize(x) {
        nodes++; parts.push(String(x.kind));
        if (ts.isIfStatement(x)||ts.isForStatement(x)||ts.isForOfStatement(x)||ts.isForInStatement(x)||ts.isWhileStatement(x)||ts.isDoStatement(x)||ts.isCaseClause(x)||ts.isCatchClause(x)||ts.isConditionalExpression(x)||(ts.isBinaryExpression(x)&&[ts.SyntaxKind.AmpersandAmpersandToken,ts.SyntaxKind.BarBarToken,ts.SyntaxKind.QuestionQuestionToken].includes(x.operatorToken.kind))) complexity++;
        ts.forEachChild(x,normalize); parts.push(')');
      }
      normalize(n);
      symbols.push({name,kind:ts.isClassDeclaration(n)?'class':'function',line:line(n.getStart(file)),end_line:line(n.end),complexity,nodes,shape:crypto.createHash('sha256').update(parts.join(',')).digest('hex')});
    }
    ts.forEachChild(n,visit);
  }
  visit(file); return {imports,symbols,usages};
}
const rl=readline.createInterface({input:process.stdin,crlfDelay:Infinity});
rl.on('line',line=>{try { console.log(JSON.stringify(analyze(JSON.parse(line)))); } catch(e) { console.log(JSON.stringify({error:String(e.message||e)})); }});
