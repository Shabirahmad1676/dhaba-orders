import React, { useCallback, useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import './styles.css';

function App() {
  const [menu, setMenu] = useState([]);
  const [orders, setOrders] = useState([]);
  const [stats, setStats] = useState({ pod: 'loading...', version: 'dev' });
  const [seenPods, setSeenPods] = useState([]);
  const [submitting, setSubmitting] = useState(null);
  const [notice, setNotice] = useState('');

  const rawVersion = import.meta.env.VITE_APP_VERSION || 'dev';
  const shortSha = rawVersion.length > 7 ? rawVersion.slice(0, 7) : rawVersion;
  const envLabel = window.location.hostname.includes('staging') ? 'STAGING' : 'PRODUCTION';

  const refreshClusterData = useCallback(async () => {
    try {
      const [menuRes, ordersRes, statsRes] = await Promise.all([
        fetch('/api/menu'),
        fetch('/api/orders'),
        fetch('/api/stats')
      ]);

      if (menuRes.ok) {
        const m = await menuRes.json();
        setMenu(m.items || []);
      }
      if (ordersRes.ok) {
        const o = await ordersRes.json();
        setOrders(Array.isArray(o) ? [...o].reverse() : []);
      }
      if (statsRes.ok) {
        const s = await statsRes.json();
        const podName = podName || s.hostname || s.host || s.service; setStats({ ...s, pod: podName });
        if (podName) {
          setSeenPods(prev => (prev.includes(podName) ? prev : [...prev, podName]));
        }
      }
    } catch {
      // Keep last known UI state during rolling updates
    }
  }, []);

  useEffect(() => {
    refreshClusterData();
    const timer = setInterval(refreshClusterData, 5000);
    return () => clearInterval(timer);
  }, [refreshClusterData]);

  async function placeOrder(itemName) {
    setSubmitting(itemName);
    setNotice('');
    try {
      const res = await fetch('/api/orders', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ item: itemName })
      });
      if (res.ok) {
        const created = await res.json();
        setOrders(prev => [created, ...prev]);
        setNotice(`Order #${created.id} (${created.item}) dispatched to kitchen queue.`);
      }
    } finally {
      setSubmitting(null);
    }
  }

  return (
    <div className="shell">
      <header className="topbar">
        <div className="brand">
          <h1>Dhaba Orders</h1>
          <p>Multi-service Kubernetes deployment on k3s &bull; Peshawar / Mardan Kitchen Ops</p>
        </div>
        <div className="badges">
          <span className="badge badge-live">&bull; {envLabel}</span>
          <span className="badge">build: {shortSha}</span>
        </div>
      </header>

      <section className="telemetry">
        <div className="stat-card">
          <div className="stat-label">Active Backend Pod</div>
          <div className="stat-value">{statpodName || '—'}</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Replicas Observed</div>
          <div className="stat-value">{seenPods.length} pod(s)</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Orders in View</div>
          <div className="stat-value">{orders.length} active</div>
        </div>
      </section>

      {notice && <div className="toast">{notice}</div>}

      <main className="grid">
        <section className="panel">
          <div className="panel-header">
            <h2>Kitchen Menu</h2>
            <span style={{ fontSize: 12, color: '#64748b' }}>PKR Pricing</span>
          </div>
          <div className="menu-list">
            {menu.length === 0 ? (
              <div className="empty">Loading menu from menu-api...</div>
            ) : (
              menu.map(item => (
                <div className="menu-item" key={item.id}>
                  <div>
                    <div className="menu-title">{item.name}</div>
                    <div className="menu-meta">PKR {item.price_pkr.toLocaleString()}</div>
                  </div>
                  <button
                    className="btn"
                    disabled={submitting === item.name}
                    onClick={() => placeOrder(item.name)}
                  >
                    {submitting === item.name ? 'Ordering...' : 'Order Now'}
                  </button>
                </div>
              ))
            )}
          </div>
        </section>

        <section className="panel">
          <div className="panel-header">
            <h2>Live Order Feed</h2>
            <button className="btn btn-ghost" onClick={refreshClusterData}>
              Ping Pod
            </button>
          </div>
          <div className="order-list">
            {orders.length === 0 ? (
              <div className="empty">No orders received yet.</div>
            ) : (
              orders.map(o => (
                <div className="order-row" key={`${o.id}-${o.item}`}>
                  <div>
                    <span className="order-id">#{o.id}</span>
                    <strong>{o.item}</strong>
                  </div>
                  <span className={`pill ${o.status === 'ready' ? 'pill-ready' : 'pill-new'}`}>
                    {o.status}
                  </span>
                </div>
              ))
            )}
          </div>
        </section>
      </main>
    </div>
  );
}

createRoot(document.getElementById('root')).render(<App />);
