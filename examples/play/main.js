import createGame from './game.mjs';

const translations = {
  en: ['Cup Catch', 'Cakes', 'Time', 'Lives', 'Catch 12 rice cakes in 45 seconds. Each green chili costs one heart.',
    'Move with ← → or A/D, point, or drag. Space pauses. R resets.',
    'Start', 'Pause', 'Resume', 'Reset', 'Paused', 'Cup full!', 'Try again', 'Play again', 'Language', 'Could not load the game.'],
  ko: ['컵 캐치', '떡', '시간', '기회', '45초 안에 떡 12개를 받아 보세요. 풋고추를 받으면 하트가 하나 줄어요.',
    '← → 또는 A/D, 마우스나 터치로 이동 · Space 일시정지 · R 초기화',
    '시작', '일시정지', '계속', '초기화', '잠시 쉬는 중', '컵을 채웠어요!', '아쉬워요!', '다시 도전', '언어', '게임을 불러올 수 없습니다.'],
  ja: ['カップキャッチ', 'おもち', '時間', 'ライフ', '45秒以内におもちを12個キャッチ。青唐辛子を取るとハートが1個減ります。',
    '← → または A/D、マウス、タッチで移動。Space で一時停止、R でリセット。',
    'スタート', '一時停止', '再開', 'リセット', '一時停止中', 'カップがいっぱい！', '残念！', 'もう一度', '言語', 'ゲームを読み込めませんでした。'],
  'zh-CN': ['纸杯接接乐', '年糕', '时间', '生命', '在 45 秒内接住 12 块年糕。每接到一根青辣椒就会失去一颗心。',
    '按 ← → 或 A/D、移动鼠标或拖动屏幕来移动纸杯。空格键暂停，R 键重置。',
    '开始', '暂停', '继续', '重置', '已暂停', '装满了！', '真可惜！', '再玩一次', '语言', '无法加载游戏。'],
};
const $ = id => document.getElementById(id);
const url = new URL(location.href);
const code = (url.searchParams.get('lang') || navigator.language).toLowerCase().split('-')[0];
const lang = code === 'zh' ? 'zh-CN' : Object.hasOwn(translations, code) ? code : 'en';
const [title, cakes, time, lives, goal, hint, start, pause, resume, reset, paused, won, lost, again, language, failed] = translations[lang];
document.documentElement.lang = lang;
document.title = title + ' · CUPBOKKI';
$('back').href = '../?lang=' + lang;
$('language').value = lang;
$('language').setAttribute('aria-label', language);
$('language').onchange = event => {
  url.searchParams.set('lang', event.target.value);
  location.assign(url);
};
for (const [id, label] of Object.entries({title, goal, hint, scoreLabel:cakes, timeLabel:time, lifeLabel:lives, reset, pause})) {
  $(id).textContent = label;
}

const canvas = document.querySelector('canvas');
canvas.setAttribute('aria-label', title);
const ctx = canvas.getContext('2d');
ctx.scale(2, 2);
const ink = '#573e3c';
function oval(x,y,rx,ry,color) {
  ctx.beginPath();
  ctx.ellipse(x,y,rx,ry,0,0,2*Math.PI);
  ctx.fillStyle=color;
  ctx.fill();
}
function shape(color, path, outline) {
  const p = new Path2D(path);
  ctx.fillStyle=color;
  ctx.fill(p);
  if (outline) {
    ctx.strokeStyle=outline;
    ctx.stroke(p);
  }
}

// The stall stays fixed. All moving coordinates come from the Wasm simulation.
function stall() {
  ctx.fillStyle='#f9e7d9';
  ctx.fillRect(0,0,800,480);
  oval(634,118,53,53,'#fff3b9');
  for (const [x,y] of [[78,117],[500,96],[721,202]]) {
    oval(x,y,50,10,'#fff9eb');
    oval(x-10,y-7,19,16,'#fff9eb');
    oval(x+12,y-4,13,11,'#fff9eb');
  }
  shape('#c5ddd1','M0 300 Q100 177 253 284 T527 277 Q692 178 800 260 V450 H0Z');
  shape('#9fcac0','M0 267 Q130 355 265 326 T586 326 Q683 346 800 288 V450 H0Z');
  for (let x=0;x<820;x+=57) {
    oval(x,406,46,40+(x%5)*6,'#81b8a9');
    oval(x,390,5,3,'#b9d8bd');
  }
  for (let i=0;i<16;i++) {
    const color=i%2 ? '#fffaf0' : '#f3a28d';
    ctx.fillStyle=color;
    ctx.fillRect(i*50,0,50,22);
    oval(i*50+25,22,25,18,color);
  }
  ctx.fillStyle='#e3ac83';
  ctx.fillRect(0,425,800,55);
  ctx.fillStyle='#f8d5ad';
  ctx.fillRect(0,425,800,37);
  ctx.fillStyle='#ffe5c6';
  ctx.fillRect(0,425,800,4);
}
function rice(x,y,angle) {
  ctx.save();
  ctx.translate(x,y);
  ctx.rotate(angle);
  ctx.lineWidth=2.5;
  shape('#ff9266','M-12 -14 C-12 -25 12 -25 12 -14 V14 C12 25 -12 25 -12 14Z','#b64c37');
  oval(0,-14,10,5,'#ffdfb4');
  oval(-6,0,2,7,'#ffc187');
  ctx.restore();
}
function chili(x,y,angle) {
  ctx.save();
  ctx.translate(x,y);
  ctx.rotate(angle);
  ctx.lineWidth=2.5;
  shape('#388c67','M-9 -13 Q10 -21 12 -6 Q14 16 -16 22 Q-4 10 -9 -13Z','#265c4a');
  shape('#74b879','M-9 -12 Q-9 -18 -3 -18 L-7 -25 L-1 -26 L2 -18 Q11 -17 11 -10 L3 -12 L-2 -7 L-4 -12Z','#265c4a');
  oval(5,0,2,6,'#99d488');
  ctx.restore();
}
function cup(x,score,age,kind) {
  const bump = Math.max(0,1-age/15);
  ctx.save();
  ctx.translate(x,382);
  oval(0,67,47,7,'#ce9771');
  ctx.rotate(kind===2 ? Math.sin(age*1.2)*bump*0.13 : 0);
  ctx.scale(1+0.055*bump,1-0.08*bump);
  ctx.lineWidth=3;
  shape('#fffdf6','M-47 0 H47 L37 55 C34 70 -34 70 -37 55Z',ink);
  oval(0,0,50,16,ink);
  oval(0,0,47,13,'#f2dbbb');
  oval(0,4,41,8,'#dc5941');
  for (let i=0;i<Math.min(4,score);i++) {
    ctx.save();
    ctx.translate(-25+i*16,1);
    ctx.scale(0.52,0.5);
    rice(0,0,i%2 ? 0.56 : -0.35);
    ctx.restore();
  }
  for (const side of [-1,1]) {
    oval(side*14,33,3,4,ink);
    oval(side*23,40,5,3,'#f6b7a3');
  }
  ctx.beginPath();
  ctx.moveTo(-6,39);
  ctx.quadraticCurveTo(0,kind===2 && age<30 ? 33 : 48,6,39);
  ctx.strokeStyle=ink;
  ctx.stroke();
  ctx.restore();
}

function play(game) {
  const [address,count] = game.items();
  // One direct view over the four i32 fields of every Drop. Reacquire on growth.
  let drops = game.view(Int32Array, address, count*4);
  let mode, target, last, remainder;
  const keys = new Set();
  const set = (id,text) => {
    if ($(id).textContent !== text) $(id).textContent=text;
  };
  function draw() {
    const [tick,x,score,hearts,outcome,lastTick,lastX,kind] = game.state();
    if (drops.buffer !== game.memory.buffer) drops = game.view(Int32Array,address,count*4);
    set('score',score+' / '+game.goal());
    set('hearts','♥'.repeat(hearts)+'♡'.repeat(3-hearts));
    set('time','0:'+String(Math.ceil((game.duration()-tick)/60)).padStart(2,'0'));
    stall();
    for (let i=0; i<drops.length; i+=4) {
      const food=drops[i+3];
      if (!food) continue;
      (food===1 ? rice : chili)(drops[i],drops[i+1],0.6*Math.sin(tick/26+i));
    }
    const age=tick-lastTick;
    cup(x,score,age,kind);
    if (age<30) {
      ctx.fillStyle=kind===1 ? '#783126' : '#174c43';
      ctx.font='bold 24px system-ui';
      ctx.textAlign='center';
      ctx.fillText(kind===1 ? '+1' : '−♥',lastX,348-age*1.6);
    }
    if (outcome && mode==='run') change(outcome===1 ? 'win' : 'loss');
  }
  function change(next) {
    mode=next;
    document.body.dataset.phase=mode;
    $('panel').hidden=mode==='run';
    set('notice',({pause:paused,win:won,loss:lost})[mode] || '');
    set('action',mode==='ready' ? start : mode==='pause' ? resume : again);
    set('pause',mode==='pause' ? resume : pause);
    $('pause').disabled=mode!=='run' && mode!=='pause';
    last=performance.now();
    keys.clear();
    target=-1;
  }
  function restart(next) {
    game.reset(37);
    remainder=0;
    change(next);
    draw();
  }
  function toggle() {
    if (mode==='win'||mode==='loss') restart('run');
    else change(mode==='run' ? 'pause' : 'run');
  }
  $('action').disabled=$('reset').disabled=false;
  $('action').onclick=$('pause').onclick=toggle;
  $('reset').onclick=()=>restart('ready');

  const movement = {ArrowLeft:-1,KeyA:-1,ArrowRight:1,KeyD:1};
  window.addEventListener('keydown',event=>{
    if (event.ctrlKey || event.altKey || event.metaKey || event.target.tagName==='SELECT') return;
    if (Object.hasOwn(movement,event.code)) {
      event.preventDefault();
      if (mode==='ready') change('run');
      keys.add(event.code);
      target=-1;
    } else if (event.code==='Space' || event.code==='KeyR') {
      event.preventDefault();
      if (!event.repeat) {
        if (event.code==='Space') toggle();
        else restart('ready');
      }
    }
  });
  window.addEventListener('keyup',event=>keys.delete(event.code));
  function point(event) {
    if (mode!=='run' || !event.isPrimary) return;
    const rect=canvas.getBoundingClientRect();
    target=Math.round(800*(event.clientX-rect.left)/rect.width);
    target=Math.min(800,Math.max(0,target));
  }
  canvas.onpointerdown=event=>{
    if (!event.isPrimary) return;
    canvas.setPointerCapture(event.pointerId);
    if (mode==='ready') change('run');
    point(event);
  };
  canvas.onpointermove=point;
  window.addEventListener('blur',()=>{if(mode==='run') change('pause');});
  document.addEventListener('visibilitychange',()=>{if(document.hidden && mode==='run') change('pause');});

  function frame(now) {
    if (mode==='run') {
      remainder+=Math.max(0,Math.min(100,now-last))*60;
      last=now;
      let direction=0;
      for (const key of keys) direction+=movement[key];
      while (remainder>=1000) {
        game.step(Math.sign(direction),target);
        remainder-=1000;
      }
      draw();
    }
    requestAnimationFrame(frame);
  }
  restart('ready');
  requestAnimationFrame(frame);
}

try {
  play(await createGame());
} catch (error) {
  $('notice').textContent=failed;
  console.error(error);
}
