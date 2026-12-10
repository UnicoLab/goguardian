"use strict";

// Only edit rules that map to literal tree entries. Preserve every other glob
// verbatim, including globs below a renamed or removed folder.
const structureRules = (() => {
  const suffix = "/**/*";
  const parent = p => p.includes("/") ? p.slice(0, p.lastIndexOf("/")) : "";
  const leaf = p => p.slice(p.lastIndexOf("/") + 1);
  const join = (p, name) => p ? p + "/" + name : name;
  const within = (p, branch) => p === branch || p.startsWith(branch + "/");
  function checkName(name) {
    if (typeof name !== "string" || !name.trim() || name === "." || name === ".." ||
        /[\/\\\u0000-\u001f\u007f]/u.test(name))
      throw Error("Enter one name, such as guides or README.md. Add nested items one at a time.");
    return name;
  }
  function literal(value) {
    return value.replace(/[\[*?]/gu, c => ({"[":"[[]","*":"[*]","?":"[?]"})[c]);
  }
  function decode(raw) {
    let path="";
    for (let i=0; i<raw.length; i++) {
      const t=raw.slice(i,i+3);
      if (t==="[[]" || t==="[*]" || t==="[?]") { path+=t[1];i+=2; }
      else if ("[*?".includes(raw[i])) return null;
      else path+=raw[i];
    }
    try { path.split("/").forEach(checkName); } catch { return null; }
    return path;
  }
  function parse(pattern) {
    if(typeof pattern!=="string")return null;
    const folder=pattern.endsWith(suffix);
    const path=decode(folder ? pattern.slice(0,-suffix.length) : pattern);
    return path ? {path,kind:folder?"folder":"file"} : null;
  }
  function encode(path,kind) {
    path.split("/").forEach(checkName);
    if(!["file","folder"].includes(kind))throw Error("Choose a file or a folder.");
    return literal(path)+(kind==="folder"?suffix:"");
  }
  function node(path) {return {path,name:leaf(path),files:[],folders:[],children:new Map()};}
  function build(rules) {
    const root=node(""), nodes=new Map([["",root]]), patterns=[];
    function append(path,kind,raw) {
      let n=root;
      for(const name of path.split("/")){
        const p=join(n.path,name);
        if(!n.children.has(name)){const child=node(p);n.children.set(name,child);nodes.set(p,child);}
        n=n.children.get(name);
      }
      n[kind==="folder"?"folders":"files"].push(raw);
    }
    for(const raw of rules){
      const entry=parse(raw);
      if(entry)append(entry.path,entry.kind,raw);else patterns.push(raw);
    }
    return {root,nodes,patterns,append};
  }
  const isFolder=n=>n.path===""||n.folders.length>0||n.children.size>0;
  const conflict=n=>isFolder(n)&&n.files.length>0;
  const compare=(a,b)=>Number(isFolder(b))-Number(isFolder(a))||a.name.localeCompare(b.name);
  function insert(rules,items){
    const tree=build(rules), result=rules.slice();
    for(const {path,kind} of items){
      const raw=encode(path,kind);
      for(let p=parent(path);p;p=parent(p)){
        if(tree.nodes.get(p)?.files.length)throw Error("“"+p+"” is already a file rule. Choose another folder.");
      }
      const n=tree.nodes.get(path);
      if(n){
        if(conflict(n)||(kind==="file"&&isFolder(n))||(kind==="folder"&&n.files.length))
          throw Error("A different kind of item already uses “"+path+"”.");
        if((kind==="folder"?n.folders:n.files).length)continue;
      }
      tree.append(path,kind,raw);result.push(raw);
    }
    return result;
  }
  function move(rules,from,to){
    const tree=build(rules);
    if(!from||!tree.nodes.has(from))throw Error("Select an item in the tree first.");
    if(from===to)throw Error("The item is already here.");
    if(within(to,from))throw Error("A folder cannot move into itself.");
    if(tree.nodes.has(to))throw Error("An item already exists at “"+to+"”.");
    to.split("/").forEach(checkName);
    const target=tree.nodes.get(parent(to));
    if(!target||!isFolder(target)||target.files.length)throw Error("Choose an existing folder in the tree.");
    return rules.map(raw=>{
      const e=parse(raw);
      return e&&within(e.path,from)?encode(to+e.path.slice(from.length),e.kind):raw;
    });
  }
  function remove(rules,path){
    if(!path)throw Error("The project root stays in the tree.");
    return rules.filter(raw=>{const e=parse(raw);return !e||!within(e.path,path);});
  }
  return {parent,leaf,join,within,checkName,parse,encode,build,isFolder,conflict,compare,insert,move,remove};
})();
