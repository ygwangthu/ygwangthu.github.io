document.querySelector('#calendar input[type=date]').addEventListener('change',e=>{if(e.target.value)e.target.form.requestSubmit()});
// Equirectangular projection. Land outlines from Natural Earth, 1:110m land.
const svg = document.querySelector('#map');
const info = document.querySelector('#info');
function shape(tag, attrs) {
  const element = document.createElementNS('http://www.w3.org/2000/svg', tag);
  for (const [k,v] of Object.entries(attrs)) element.setAttribute(k, v);
  svg.append(element);
  return element;
}
shape('path',{d:coastline,fill:'#d7e3eb','fill-rule':'evenodd'});
let cx=180, cy=90, width=360, chosen;
const points = Array.from(document.querySelectorAll('#places button'), button=>{
  const x=180+Number(button.dataset.x), y=90-Number(button.dataset.y);
  const count=Number(button.querySelector('b').textContent);
  const name=button.querySelector('span').textContent;
  const text=name+' · '+count+' 个 IP · '+button.dataset.views+' 次页面请求 · '+button.dataset.pdf+' 次 PDF 请求';
  const circle=shape('circle',{cx:x,cy:y});
  const title=document.createElementNS(svg.namespaceURI,'title');
  title.textContent=text;
  circle.append(title);
  button.title=text;
  function select() {
    chosen?.forEach(n=>n.classList.remove('active'));
    chosen=[button,circle];
    chosen.forEach(n=>n.classList.add('active'));
    info.textContent=text;
    svg.append(circle);
  }
  circle.onclick=()=>{
    select();
    const list=button.parentElement;
    list.scrollTop+=button.getBoundingClientRect().top-list.getBoundingClientRect().top-list.clientHeight/2;
  };
  button.onclick=()=>{select();view(x,y,Math.min(width,32));};
  return {circle,count};
});
function view(x,y,w) {
  width=Math.min(360,Math.max(2,w));
  cx=Math.max(width/2,Math.min(360-width/2,x));
  cy=Math.max(width/4,Math.min(180-width/4,y));
  svg.setAttribute('viewBox',[cx-width/2,cy-width/4,width,width/2].join(' '));
  const scale=svg.getScreenCTM()?.a || 1;
  points.forEach(({circle,count})=>circle.setAttribute('r',Math.min(18,3+2*Math.sqrt(count))/scale));
}
document.querySelector('#world').onclick=()=>view(180,90,360);
document.querySelector('#asia').onclick=()=>view(288,55,88);
document.querySelector('#plus').onclick=()=>view(cx,cy,width/2);
document.querySelector('#minus').onclick=()=>view(cx,cy,width*2);
let drag;
svg.onpointerdown=e=>{
  if(e.target.closest('circle')) return;
  svg.setPointerCapture(e.pointerId);
  drag={x:e.clientX,y:e.clientY,cx,cy,scale:svg.getScreenCTM().a};
};
svg.onpointermove=e=>{
  if(drag)view(drag.cx-(e.clientX-drag.x)/drag.scale,drag.cy-(e.clientY-drag.y)/drag.scale,width);
};
svg.onlostpointercapture=()=>{drag=null;};
new ResizeObserver(()=>view(cx,cy,width)).observe(svg);
view(cx,cy,width);
