// node ansi2png.js out.png bg fg file.ans...  : renders captures side by side
const fs=require('fs');const [,,out,bg,fg,...files]=process.argv;
const base=['#000','#c00','#0a0','#a80','#36c','#a3a','#0aa','#ccc','#666','#f55','#5f5','#ff5','#77f','#f7f','#5ff','#fff'];
const c256=n=>n<16?base[n]:n>231?(v=>`rgb(${v},${v},${v})`)(8+(n-232)*10):(n-=16,'rgb('+[n/36|0,(n/6|0)%6,n%6].map(x=>x?55+x*40:0)+')');
function conv(t){let s={},o='';for(const p of t.split(/(\x1b\[[0-9;:]*m)/)){const m=p.match(/^\x1b\[([0-9;:]*)m$/);
 if(m){const a=m[1].replace(/:/g,';').split(';').map(Number);for(let i=0;i<a.length;i++){const x=a[i];
 if(!x)s={};else if(x==1)s.b=1;else if(x==2)s.d=1;else if(x==7)s.r=1;else if(x==22){s.b=s.d=0}else if(x==27)s.r=0;else if(x==4)s.u=1;else if(x==24)s.u=0;
 else if(x==39)s.f=0;else if(x==49)s.g=0;else if(x>=30&&x<38)s.f=base[x-30];else if(x>=90&&x<98)s.f=base[x-82];else if(x>=40&&x<48)s.g=base[x-40];
 else if(x==38||x==48){let c;if(a[i+1]==2){c=`rgb(${a.slice(i+2,i+5)})`;i+=4}else{c=c256(a[i+2]);i+=2}x==38?s.f=c:s.g=c}}}
 else if(p){let f=s.f||fg,g=s.g||'transparent';if(s.r)[f,g]=[s.g||bg,s.f||fg];
 o+=[...p].map(ch=>ch=='\n'?'\n':`<i style="color:${f};background:${g};${s.b?'font-weight:bold;':''}${s.d?'opacity:.6;':''}">${ch.replace(/&/g,'&amp;').replace(/</g,'&lt;')}</i>`).join('')}}return o}
(async()=>{const b=await require('playwright').chromium.launch();const p=await b.newPage({viewport:{width:1960,height:800}});
await p.setContent(`<style>body{margin:0;background:${bg};display:flex;flex-wrap:wrap;gap:12px}pre{margin:0;font:13px/16px "DejaVu Sans Mono",monospace}i{font-style:normal;display:inline-block;width:7.83px;height:16px;overflow:visible}</style>`+files.map(f=>'<pre>'+conv(fs.readFileSync(f,'utf8'))+'</pre>').join(''));
await p.screenshot({path:out,fullPage:true});await b.close()})();
