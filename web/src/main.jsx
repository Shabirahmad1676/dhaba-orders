import React, { useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';

function App() {
  const [menu, setMenu] = useState([]);
  const [orders, setOrders] = useState([]);
  const version = import.meta.env.VITE_APP_VERSION || 'dev';

  useEffect(() => {
    fetch('/api/menu').then(r => r.json()).then(d => setMenu(d.items || [])).catch(() => {});
    fetch('/api/orders').then(r => r.json()).then(d => setOrders(Array.isArray(d) ? d : [])).catch(() => {});
  }, []);

  return (
    <main style={{ fontFamily: 'sans-serif', maxWidth: 680, margin: '2rem auto' }}>
      <h1>Dhaba Orders <small style={{ fontSize: 14, color: '#666' }}>({version})</small></h1>
      <h2>Menu</h2>
      <ul>{menu.map(m => <li key={m.id}>{m.name} — PKR {m.price_pkr}</li>)}</ul>
      <h2>Orders</h2>
      <ul>{orders.map(o => <li key={o.id}>#{o.id} {o.item} [{o.status}]</li>)}</ul>
    </main>
  );
}

createRoot(document.getElementById('root')).render(<App />);

// build v1 for ecr
