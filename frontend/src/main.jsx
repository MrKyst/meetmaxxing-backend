import React from 'react';
import {createRoot} from 'react-dom/client';
import './style.css';

function App(){
 const [token,setToken]=React.useState(localStorage.getItem('token')||'');
 const [email,setEmail]=React.useState(''); const [password,setPassword]=React.useState('');
 const [name,setName]=React.useState(''); const [register,setRegister]=React.useState(false);
 const [meetings,setMeetings]=React.useState([]); const [title,setTitle]=React.useState('');
 const [description,setDescription]=React.useState(''); const [mode,setMode]=React.useState('bounded');
 const [decision,setDecision]=React.useState('organizer'); const [start,setStart]=React.useState('');
 const [end,setEnd]=React.useState(''); const [error,setError]=React.useState('');
 const api=async(path,opts={})=>{const res=await fetch('/api/v1'+path,{...opts,headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{}),...opts.headers}});if(!res.ok)throw new Error((await res.json()).error||'Request failed');return res.status===204?null:res.json()};
 const load=async()=>{try{setMeetings(await api('/meetings'))}catch(e){setError(e.message)}};
 React.useEffect(()=>{if(token)load()},[token]);
 async function auth(e){e.preventDefault();setError('');try{const data=await api('/auth/'+(register?'register':'login'),{method:'POST',body:JSON.stringify({email,password,display_name:name})});localStorage.setItem('token',data.token);setToken(data.token)}catch(e){setError(e.message)}}
 async function create(e){e.preventDefault();setError('');try{const slots=mode==='bounded'?[{starts_at:new Date(start).toISOString(),ends_at:new Date(end).toISOString(),priority:0}]:[];await api('/meetings',{method:'POST',body:JSON.stringify({title,description,mode,decision_mode:decision,slots})});setTitle('');setDescription('');load()}catch(e){setError(e.message)}}
 if(!token)return <main className="auth"><h1>Meetmaxxing</h1><p>Планируйте встречи вместе</p><form onSubmit={auth}>{register&&<input placeholder="Имя" value={name} onChange={e=>setName(e.target.value)} required/>}<input type="email" placeholder="Почта" value={email} onChange={e=>setEmail(e.target.value)} required/><input type="password" placeholder="Пароль (от 10 символов)" value={password} onChange={e=>setPassword(e.target.value)} required/><button>{register?'Создать аккаунт':'Войти'}</button></form><a onClick={()=>setRegister(!register)}>{register?'Уже есть аккаунт? Войти':'Регистрация'}</a>{error&&<p className="error">{error}</p>}</main>;
 return <main><header><h1>Meetmaxxing</h1><button className="secondary" onClick={()=>{localStorage.removeItem('token');setToken('')}}>Выйти</button></header><section className="panel"><h2>Новая встреча</h2><form onSubmit={create}><input placeholder="Название встречи" value={title} onChange={e=>setTitle(e.target.value)} required/><textarea placeholder="Описание" value={description} onChange={e=>setDescription(e.target.value)}/><label>Тип встречи<select value={mode} onChange={e=>setMode(e.target.value)}><option value="bounded">В заданных рамках</option><option value="free">Свободный выбор</option></select></label>{mode==='bounded'&&<div className="dates"><label>Начало<input type="datetime-local" value={start} onChange={e=>setStart(e.target.value)} required/></label><label>Окончание<input type="datetime-local" value={end} onChange={e=>setEnd(e.target.value)} required/></label></div>}<label>Принятие решения<select value={decision} onChange={e=>setDecision(e.target.value)}><option value="organizer">Организатор выбирает</option><option value="automatic">Автоматически</option></select></label><button>Создать встречу</button></form>{error&&<p className="error">{error}</p>}</section><section><h2>Мои встречи</h2>{meetings.length===0?<p>Пока нет встреч</p>:meetings.map(m=><article className="meeting" key={m.id}><h3>{m.title}</h3><p>{m.description}</p><small>{m.mode==='bounded'?'В заданных рамках':'Свободный выбор'} · {m.status==='voting'?'Идёт голосование':'Завершена'}</small><code>{m.id}</code></article>)}</section></main>
}
createRoot(document.getElementById('root')).render(<App/>);
