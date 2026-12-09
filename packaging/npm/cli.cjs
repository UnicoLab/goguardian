#!/usr/bin/env node
'use strict';
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const platform = {darwin:'darwin',linux:'linux',win32:'windows'}[process.platform];
const arch = {x64:'amd64',arm64:'arm64'}[process.arch];
if (!platform || !arch || (platform==='windows' && arch!=='amd64')) {
  console.error(`GoGuardian: unsupported platform ${process.platform}/${process.arch}`); process.exit(2);
}
const binary=path.join(__dirname,'bin',`guardgo-${platform}-${arch}${platform==='windows'?'.exe':''}`);
const result=spawnSync(binary,process.argv.slice(2),{stdio:'inherit',windowsHide:true});
if (result.error) {console.error(result.error.message); process.exit(2);}
if (result.signal) {console.error(`GoGuardian terminated by ${result.signal}`);process.exit(2);}
process.exit(result.status ?? 2);
