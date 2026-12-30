const form = document.querySelector('#editor');
const field = name => form.elements.namedItem(name);
const statusLine = document.querySelector('#status');
document.querySelector('#lookup')?.addEventListener('click', async () => {
  const doi = document.querySelector('#doi').value.trim().replace(/^https?:\/\/(dx\.)?doi\.org\//i,'');
  if (!/^10\.\d+\/.+/.test(doi)) {statusLine.textContent='请填写 DOI'; return;}
  statusLine.textContent='正在查询 Crossref…';
  try {
    const res = await fetch('https://api.crossref.org/works/'+encodeURIComponent(doi),{credentials:'omit',signal:AbortSignal.timeout(12000)});
    if (!res.ok) throw Error();
    const {message:p}=await res.json();
    const [year,month=1]=p.published['date-parts'][0];
    const values={title:p.title[0], authors:p.author.map(a=>a.name||[a.given,a.family].filter(Boolean).join(' ')).join(', '),
      date:year+'-'+String(month).padStart(2,'0'),venue:p['container-title']?.[0],short:p['short-container-title']?.[0],link:'https://doi.org/'+p.DOI};
    for (const [k,v] of Object.entries(values)) field(k).value=v||'';
    statusLine.textContent='已填入，请核对作者、年月和刊名后发布。';
  } catch {statusLine.textContent='未查到或网络不可用，可手动填写。';}
});
document.querySelector('#delete')?.addEventListener('click',e=>{if(!confirm('删除这条记录？')) e.preventDefault()});
