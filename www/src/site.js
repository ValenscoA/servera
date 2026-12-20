// servera.build: each part runs only on a page that has it.
const $=(s,r=document)=>r.querySelector(s),$$=(s,r=document)=>[...r.querySelectorAll(s)];
const still=matchMedia('(prefers-reduced-motion: reduce)').matches;
const wait=ms=>new Promise(r=>setTimeout(r,still?0:ms));
// each thing plays once, when it comes into view
const once=(el,fn,th=.35)=>{if(!el)return;const io=new IntersectionObserver(es=>{if(es[0].isIntersecting){io.disconnect();fn()}},{threshold:th});io.observe(el)};

addEventListener('scroll',()=>$('#nav')?.classList.toggle('scrolled',scrollY>8),{passive:true});

// copy, with a pressed state and a word that fades
$$('[data-copy]').forEach(b=>b.addEventListener('click',()=>{
  navigator.clipboard?.writeText(b.dataset.copy);
  b.classList.add('done');setTimeout(()=>b.classList.remove('done'),1600);
}));

$$('.reveal').forEach(el=>once(el,()=>el.classList.add('in'),.12));

// the canvas is drawn at its own size and scaled to the window, as the dashboard's is; its lines
// run from each card's right edge to the next one's left. Then a change goes out.
if($('#board')){
  const fit=()=>{const b=$('#board');b.style.setProperty('--s',Math.min(1,b.clientWidth/1004))};
  const svg=$('#edges');svg.setAttribute('viewBox','0 0 1004 430');
  svg.innerHTML=[['web','api'],['api','pg'],['api','redis'],['worker','pg']].map(([f,t])=>{const a=$('#'+f),c=$('#'+t);
    const x1=a.offsetLeft+a.offsetWidth,y1=a.offsetTop+a.offsetHeight/2,x2=c.offsetLeft,y2=c.offsetTop+c.offsetHeight/2,m=(x1+x2)/2;
    return `<path d="M${x1} ${y1} C ${m} ${y1} ${m} ${y2} ${x2} ${y2}"/>`}).join('');
  fit();addEventListener('resize',fit);
  once($('#board'),async()=>{
    const api=$('#api'),st=$('#apist'),ch=$('#change');
    await wait(900);ch.classList.add('press');await wait(160);ch.classList.remove('press');await wait(200);ch.classList.add('gone');
    api.classList.add('busy');
    for(let s=1;s<=14;s++){st.textContent=`Building 0:${String(s).padStart(2,'0')}`;await wait(180)}
    st.textContent='Deploying';await wait(1100);
    api.classList.remove('busy');api.classList.add('live');st.textContent='Live';
  },.15);
}

// the platform's tabs, each with a moment that plays the first time it is shown
if($('.tabs')){
  const SAY=[
   ['Push, and it is live.','Railpack or your Dockerfile builds it; the new version takes traffic only once it answers, and a database deploy that does not start rolls back.',[]],
   ['A preview for every pull request.','Its own environment, empty databases and a link on the pull request. Closing it removes everything.',[]],
   ['Databases you can rewind.','Postgres with a standby on another server, off-site backups and point-in-time recovery, checked by a restore drill every week.',[['7 days','back, to the second; up to 30'],['Weekly','restore drill, automatic']]],
   ['Domains with TLS, done.','Point a domain at your server and the certificate follows. Cloudflare can set up the records for you.',[]],
  ];
  const LOG=['Cloning servera-build/storefront@a41c9e2','Railpack detected Node 22 · pnpm','Installing 412 packages','Building the image','Pushing to the registry','Starting 2 replicas','Health check passed on port 3000','<span class="ok">Live · the old version stopped after it drained</span>'];
  let tab=0;const played={};
  const say=i=>{const[s,p,f]=SAY[i];$('#say').innerHTML=`<h3>${s}</h3><p>${p}</p>${f.length?`<div class="fact">${f.map(([b,t])=>`<div><b>${b}</b><span>${t}</span></div>`).join('')}</div>`:''}`};
  const pill=()=>{const b=$(`.tabs button[data-p="${tab}"]`),p=$('.tabs .pill');p.style.left=b.offsetLeft+'px';p.style.width=b.offsetWidth+'px'};
  const play=async i=>{
    if(played[i])return;played[i]=1;
    if(i==0){const l=$('#log');l.innerHTML=LOG.map((x,k)=>`<div><span class="t">0:${String(k*5).padStart(2,'0')}</span>${x}</div>`).join('');for(const d of $$('div',l)){await wait(420);d.classList.add('in')}}
    if(i==1){await wait(1600);const p=$('#pr2');p.classList.remove('wait');$('.s',p).lastChild.textContent='Ready'}
    if(i==2){await wait(300);$('#fill').style.width='26.7%';$('#knob').style.left='26.7%';await wait(400);
      let m=9*60;for(let k=0;k<24;k++){m+=7;$('#knob').dataset.t=`Tue ${String(Math.floor(m/60)).padStart(2,'0')}:${String(m%60).padStart(2,'0')}`;await wait(60)}
      $('#knob').dataset.t='Tue 14:32:07'}
    if(i==3){for(const s of $$('#dsteps .step')){s.classList.add('now');await wait(1100);s.classList.remove('now');s.classList.add('done')}}
  };
  const select=i=>{tab=i;$$('.tabs button').forEach(b=>b.setAttribute('aria-selected',b.dataset.p==i));$$('.pane').forEach(p=>p.classList.toggle('on',p.dataset.p==i));say(i);pill();play(i)};
  $$('.tabs button').forEach(b=>b.addEventListener('click',()=>select(+b.dataset.p)));
  say(0);requestAnimationFrame(pill);addEventListener('resize',pill);
  once($('.feature'),()=>play(0));
}

// the recordings play only while they are in view
for(const v of $$('#macvideo,#tplvideo'))if(!still)new IntersectionObserver(es=>{es[0].isIntersecting?v.play().catch(()=>{}):v.pause()},{threshold:.25}).observe(v);

// the agent's terminal
once($('#term'),async()=>{for(const d of $$('#term div')){await wait(d.textContent.trim()?520:200);d.classList.add('in')}});

// the template search: on the home page it opens the clipped grid; on the gallery it hides the
// categories with nothing left
$('#q')?.addEventListener('input',e=>{
  const q=e.target.value.trim().toLowerCase();
  if(q){$('#grid')?.classList.remove('clip');$('.allbtn')?.remove()}
  $$('.tpl').forEach(t=>t.classList.toggle('out',!!q&&!t.dataset.name.includes(q)));
  $$('.tg-cat').forEach(c=>c.hidden=!!q&&!$('.tpl:not(.out)',c));
  const none=$('.tg-empty');if(none)none.hidden=!$$('.tpl').every(t=>t.classList.contains('out'));
});

// moving a project in
once($('#mig'),async()=>{let gb=0;while(gb<2.4){gb=Math.min(2.4,gb+.08);$('#copyr').textContent=`${gb.toFixed(1)} of 2.4 GB`;$('#copybar').style.width=(gb/2.4*100)+'%';await wait(70)}
  await wait(300);$('#copyrow').className='row done';$('#bar2').classList.add('done');$('#lastrow').className='row now'});
