import React, { useState, useEffect } from 'react';

const API_BASE = window.location.origin.includes('-3000.')
  ? window.location.origin.replace('-3000.', '-8080.') // Codespaces環境用
  : `${window.location.protocol}//${window.location.hostname}:8080`; // AWS / ローカル環境用

function App() {
  const [tableNo, setTableNo] = useState(1);
  const [activeTab, setActiveTab] = useState('menu'); // 'menu', 'confirm', 'history'
  const [menuItems, setMenuItems] = useState([]);
  const [cart, setCart] = useState({}); // { menuId: quantity }
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(false);

  const fetchOptions = (options = {}) => {
    return {
      ...options,
      credentials: 'include',
    };
  };

  useEffect(() => {
    fetchMenu();
  }, []);

  useEffect(() => {
    if (activeTab === 'history') {
      fetchOrders();
    }
  }, [activeTab, tableNo]);

  const fetchMenu = async () => {
    try {
      const res = await fetch(`${API_BASE}/api/menu`, fetchOptions());
      if (res.ok) {
        const data = await res.json();
        setMenuItems(data || []);
      }
    } catch (e) {
      console.error("メニュー取得エラー:", e);
    }
  };

  const fetchOrders = async () => {
    try {
      const res = await fetch(`${API_BASE}/api/orders?table_no=${tableNo}`, fetchOptions());
      if (res.ok) {
        const data = await res.json();
        setOrders(data || []);
      }
    } catch (e) {
      console.error("注文履歴取得エラー:", e);
    }
  };

  const updateCart = (menuId, delta) => {
    setCart((prev) => {
      const current = prev[menuId] || 0;
      const updated = current + delta;
      if (updated <= 0) {
        const newCart = { ...prev };
        delete newCart[menuId];
        return newCart;
      }
      return { ...prev, [menuId]: updated };
    });
  };

  const getCartTotal = () => {
    return Object.entries(cart).reduce((sum, [menuId, qty]) => {
      const item = menuItems.find((m) => m.id === Number(menuId));
      return sum + (item ? item.price * qty : 0);
    }, 0);
  };

  const getCartCount = () => {
    return Object.values(cart).reduce((sum, qty) => sum + qty, 0);
  };

  const handleOrderSubmit = async () => {
    const items = Object.entries(cart).map(([menuId, quantity]) => ({
      menu_id: Number(menuId),
      quantity,
    }));

    if (items.length === 0) return;

    setLoading(true);
    try {
      const res = await fetch(`${API_BASE}/api/orders`, fetchOptions({
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          table_no: Number(tableNo),
          items,
        }),
      }));

      if (res.ok) {
        alert('注文が完了しました！');
        setCart({});
        setActiveTab('history');
      } else {
        alert('注文処理に失敗しました。');
      }
    } catch (e) {
      console.error(e);
      alert('通信エラーが発生しました。');
    } finally {
      setLoading(false);
    }
  };

  const handleCheckout = async () => {
    if (!window.confirm(`卓番 ${tableNo} の未精算の注文をすべて精算しますか？`)) return;

    setLoading(true);
    try {
      const res = await fetch(`${API_BASE}/api/orders/checkout?table_no=${tableNo}`, fetchOptions({
        method: 'POST',
      }));

      if (res.ok) {
        alert('お会計が完了しました。ご利用ありがとうございました！');
        fetchOrders();
      } else {
        alert('精算処理に失敗しました。');
      }
    } catch (e) {
      console.error(e);
      alert('通信エラーが発生しました。');
    } finally {
      setLoading(false);
    }
  };

  const pendingOrders = orders.filter((o) => o.status === 'pending');
  const pendingTotal = pendingOrders.reduce((sum, o) => sum + o.total_amount, 0);

  return (
    <div className="app-container">
      <header className="navbar">
        <div className="nav-content">
          <h1 className="logo" onClick={() => setActiveTab('menu')}> Ceylon Spice Curry</h1>
          <div className="table-selector">
            <label htmlFor="table-select">卓番号: </label>
            <input
              id="table-select"
              type="number"
              min="1"
              max="20"
              value={tableNo}
              onChange={(e) => setTableNo(Number(e.target.value))}
            />
          </div>
        </div>
      </header>

      <nav className="tab-bar">
        <button
          className={`tab-item ${activeTab === 'menu' ? 'active' : ''}`}
          onClick={() => setActiveTab('menu')}
        >
          メニュー選択
        </button>
        <button
          className={`tab-item ${activeTab === 'confirm' ? 'active' : ''}`}
          onClick={() => setActiveTab('confirm')}
        >
          注文確認 ({getCartCount()})
        </button>
        <button
          className={`tab-item ${activeTab === 'history' ? 'active' : ''}`}
          onClick={() => setActiveTab('history')}
        >
          注文履歴・精算
        </button>
      </nav>

      <main className="main-layout">
        {/* メニュー一覧画面 */}
        {activeTab === 'menu' && (
          <section className="menu-section">
            <h2 className="section-title">スリランカカレー メニュー</h2>
            <div className="menu-grid">
              {menuItems.map((item) => {
                const qty = cart[item.id] || 0;
                return (
                  <div key={item.id} className="menu-card card">
                    <img src={item.image_url} alt={item.name} className="menu-img" />
                    <div className="menu-info">
                      <h3>{item.name}</h3>
                      <p className="menu-desc">{item.description}</p>
                      <div className="menu-bottom">
                        <span className="menu-price">¥{item.price.toLocaleString()}</span>
                        <div className="quantity-control">
                          <button onClick={() => updateCart(item.id, -1)} disabled={qty === 0}>-</button>
                          <span className="qty">{qty}</span>
                          <button onClick={() => updateCart(item.id, 1)}>+</button>
                        </div>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
            {getCartCount() > 0 && (
              <div className="floating-cart-bar">
                <span>選択中: {getCartCount()} 点 (¥{getCartTotal().toLocaleString()})</span>
                <button className="btn-primary" onClick={() => setActiveTab('confirm')}>注文確認へ</button>
              </div>
            )}
          </section>
        )}

        {/* 注文確認画面 */}
        {activeTab === 'confirm' && (
          <section className="confirm-section card">
            <h2 className="section-title">ご注文内容の確認 (卓番号: {tableNo})</h2>
            {Object.keys(cart).length === 0 ? (
              <p className="empty-message">カートに商品が入っていません。</p>
            ) : (
              <>
                <ul className="cart-list">
                  {Object.entries(cart).map(([menuId, qty]) => {
                    const item = menuItems.find((m) => m.id === Number(menuId));
                    if (!item) return null;
                    return (
                      <li key={menuId} className="cart-item">
                        <div className="cart-item-info">
                          <span className="cart-item-name">{item.name}</span>
                          <span className="cart-item-price">¥{item.price.toLocaleString()} × {qty}</span>
                        </div>
                        <div className="quantity-control">
                          <button onClick={() => updateCart(item.id, -1)}>-</button>
                          <span className="qty">{qty}</span>
                          <button onClick={() => updateCart(item.id, 1)}>+</button>
                        </div>
                      </li>
                    );
                  })}
                </ul>
                <div className="cart-summary">
                  <div className="total-row">
                    <span>合計金額（税込）:</span>
                    <span className="total-price">¥{getCartTotal().toLocaleString()}</span>
                  </div>
                  <button
                    className="btn-primary btn-block"
                    onClick={handleOrderSubmit}
                    disabled={loading}
                  >
                    {loading ? '送信中...' : '注文を確定する'}
                  </button>
                </div>
              </>
            )}
          </section>
        )}

        {/* 注文履歴・精算画面 */}
        {activeTab === 'history' && (
          <section className="history-section">
            <div className="history-header card">
              <h2>卓番号 {tableNo} の注文状況</h2>
              <div className="checkout-box">
                <div>
                  <span className="checkout-label">未精算合計:</span>
                  <span className="checkout-amount">¥{pendingTotal.toLocaleString()}</span>
                </div>
                <button
                  className="btn-success"
                  onClick={handleCheckout}
                  disabled={pendingTotal === 0 || loading}
                >
                  お会計・精算する
                </button>
              </div>
            </div>

            <h3 className="sub-title">注文履歴</h3>
            <div className="orders-list">
              {orders.map((order) => (
                <div key={order.id} className="order-card card">
                  <div className="order-header">
                    <div>
                      <span className="order-id">注文ID: #{order.id}</span>
                      <span className="order-time">{new Date(order.created_at).toLocaleString()}</span>
                    </div>
                    <span className={`status-badge ${order.status}`}>
                      {order.status === 'pending' ? '未精算' : '精算済み'}
                    </span>
                  </div>
                  <ul className="order-items-list">
                    {order.items.map((item) => (
                      <li key={item.id}>
                        <span>{item.menu_name}</span>
                        <span>¥{item.price.toLocaleString()} × {item.quantity}</span>
                      </li>
                    ))}
                  </ul>
                  <div className="order-footer">
                    <span>小計:</span>
                    <span className="order-subtotal">¥{order.total_amount.toLocaleString()}</span>
                  </div>
                </div>
              ))}
              {orders.length === 0 && <p className="empty-message">注文履歴はありません。</p>}
            </div>
          </section>
        )}
      </main>
    </div>
  );
}

export default App;