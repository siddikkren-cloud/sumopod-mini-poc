import { useState } from "react";

const API_URL = "http://localhost:8080";

export default function App() {
  const [mode, setMode] = useState("login"); // "login" | "register"
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [user, setUser] = useState(null); // { id, email, balance }

  const [topupAmount, setTopupAmount] = useState("50000");

  const [containerName, setContainerName] = useState("my-web-app");
  const [containerImage, setContainerImage] = useState("nginx:latest");
  const [containers, setContainers] = useState([]);

  const [prompt, setPrompt] = useState("");
  const [aiReply, setAiReply] = useState("");

  const [statusMsg, setStatusMsg] = useState("");
  const [loading, setLoading] = useState(false);

  async function fetchContainers(userId) {
    try {
      const res = await fetch(`${API_URL}/containers?user_id=${userId}`);
      const data = await res.json();
      if (res.ok && Array.isArray(data.containers)) {
        setContainers(data.containers);
      }
    } catch {
      // Abaikan error jaringan sesaat saat refresh daftar
    }
  }

  async function handleAuth(e) {
    e.preventDefault();
    setLoading(true);
    setStatusMsg("");
    try {
      const endpoint = mode === "login" ? "/login" : "/register";
      const res = await fetch(`${API_URL}${endpoint}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password }),
      });
      const data = await res.json();
      if (!res.ok) {
        setStatusMsg(`❌ ${data.error || "Gagal autentikasi"}`);
      } else {
        setUser(data.user);
        setStatusMsg(`✅ ${data.message}`);
        setPassword("");
        fetchContainers(data.user.id);
      }
    } catch {
      setStatusMsg("❌ Gagal terhubung ke backend (pastikan Go berjalan di port 8080)");
    } finally {
      setLoading(false);
    }
  }

  async function handleTopup(e) {
    e.preventDefault();
    if (!user) return;
    setLoading(true);
    setStatusMsg("");
    try {
      const res = await fetch(`${API_URL}/topup`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          user_id: user.id,
          amount: Number(topupAmount),
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        setStatusMsg(`❌ ${data.error || "Top-up gagal"}`);
      } else {
        setUser((prev) => ({ ...prev, balance: data.balance }));
        setStatusMsg(`✅ ${data.message} (+${Number(topupAmount).toLocaleString("id-ID")})`);
      }
    } catch {
      setStatusMsg("❌ Gagal memproses top-up");
    } finally {
      setLoading(false);
    }
  }

  async function handleDeployContainer(e) {
    e.preventDefault();
    if (!user) return;
    setLoading(true);
    setStatusMsg("");
    try {
      const res = await fetch(`${API_URL}/containers`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          user_id: user.id,
          name: containerName,
          image: containerImage,
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        setStatusMsg(`❌ ${data.error || "Deploy container gagal"}`);
      } else {
        setUser((prev) => ({ ...prev, balance: data.remaining_balance }));
        setStatusMsg(`✅ ${data.message} (Biaya: ${data.cost})`);
        fetchContainers(user.id);
      }
    } catch {
      setStatusMsg("❌ Gagal deploy container");
    } finally {
      setLoading(false);
    }
  }

  async function handleAskAI(e) {
    e.preventDefault();
    if (!user || !prompt.trim()) return;
    setLoading(true);
    setStatusMsg("");
    try {
      const res = await fetch(`${API_URL}/ai/chat`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          user_id: user.id,
          prompt,
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        setStatusMsg(`❌ ${data.error || "Chat AI gagal"}`);
      } else {
        setUser((prev) => ({ ...prev, balance: data.remaining_balance }));
        setAiReply(data.reply);
        setStatusMsg(`✅ ${data.message} (Biaya: ${data.cost})`);
      }
    } catch {
      setStatusMsg("❌ Gagal menghubungi endpoint AI");
    } finally {
      setLoading(false);
    }
  }

  function handleLogout() {
    setUser(null);
    setContainers([]);
    setAiReply("");
    setStatusMsg("Anda telah logout.");
  }

  return (
    <div style={styles.page}>
      <div style={styles.container}>
        <header style={styles.header}>
          <div>
            <h1 style={styles.title}>Sumopod Mini Console</h1>
            <p style={styles.subtitle}>
              Cloud Container & AI Wrapper POC (Golang + PostgreSQL Neon + React Vite)
            </p>
          </div>
          {user && (
            <div style={styles.walletBox}>
              <div style={styles.userEmail}>{user.email}</div>
              <div style={styles.balance}>
                Saldo: Rp {Number(user.balance).toLocaleString("id-ID")}
              </div>
              <button style={styles.btnSecondary} onClick={handleLogout}>
                Logout
              </button>
            </div>
          )}
        </header>

        {statusMsg && <div style={styles.statusBanner}>{statusMsg}</div>}

        {!user ? (
          <div style={styles.card}>
            <div style={styles.tabRow}>
              <button
                type="button"
                style={mode === "login" ? styles.tabActive : styles.tab}
                onClick={() => setMode("login")}
              >
                Login
              </button>
              <button
                type="button"
                style={mode === "register" ? styles.tabActive : styles.tab}
                onClick={() => setMode("register")}
              >
                Register
              </button>
            </div>

            <form onSubmit={handleAuth} style={styles.form}>
              <label style={styles.label}>Email</label>
              <input
                type="email"
                required
                placeholder="user1@sumopod.local"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                style={styles.input}
              />

              <label style={styles.label}>Password</label>
              <input
                type="password"
                required
                placeholder="Minimal 6 karakter"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                style={styles.input}
              />

              <button type="submit" disabled={loading} style={styles.btnPrimary}>
                {loading
                  ? "Memproses..."
                  : mode === "login"
                  ? "Masuk ke Dashboard"
                  : "Daftar Akun Baru"}
              </button>
            </form>
          </div>
        ) : (
          <div style={styles.grid}>
            {/* Panel 1: Top-Up Saldo */}
            <div style={styles.card}>
              <h2 style={styles.cardTitle}>💳 Top-Up Saldo (Sandbox)</h2>
              <form onSubmit={handleTopup} style={styles.form}>
                <label style={styles.label}>Nominal Top-Up (Rp)</label>
                <input
                  type="number"
                  min="1000"
                  step="1000"
                  required
                  value={topupAmount}
                  onChange={(e) => setTopupAmount(e.target.value)}
                  style={styles.input}
                />
                <button type="submit" disabled={loading} style={styles.btnPrimary}>
                  {loading ? "Memproses..." : "Top-Up Sekarang"}
                </button>
              </form>
            </div>

            {/* Panel 2: Deploy Container */}
            <div style={styles.card}>
              <h2 style={styles.cardTitle}>🐳 Deploy Container (Biaya Rp 5.000)</h2>
              <form onSubmit={handleDeployContainer} style={styles.form}>
                <label style={styles.label}>Nama Container</label>
                <input
                  type="text"
                  required
                  value={containerName}
                  onChange={(e) => setContainerName(e.target.value)}
                  style={styles.input}
                />

                <label style={styles.label}>Image</label>
                <input
                  type="text"
                  required
                  value={containerImage}
                  onChange={(e) => setContainerImage(e.target.value)}
                  style={styles.input}
                />

                <button type="submit" disabled={loading} style={styles.btnPrimary}>
                  {loading ? "Deploying..." : "Deploy Container"}
                </button>
              </form>
            </div>

            {/* Panel 3: Daftar Container Aktif */}
            <div style={{ ...styles.card, ...styles.fullWidth }}>
              <div style={styles.cardHeaderRow}>
                <h2 style={styles.cardTitle}>📦 Container Saya ({containers.length})</h2>
                <button
                  type="button"
                  style={styles.btnSecondary}
                  onClick={() => fetchContainers(user.id)}
                >
                  Refresh
                </button>
              </div>
              {containers.length === 0 ? (
                <p style={styles.muted}>Belum ada container yang di-deploy.</p>
              ) : (
                <div style={styles.tableWrap}>
                  <table style={styles.table}>
                    <thead>
                      <tr>
                        <th style={styles.th}>ID</th>
                        <th style={styles.th}>Nama</th>
                        <th style={styles.th}>Image</th>
                        <th style={styles.th}>Port</th>
                        <th style={styles.th}>Status</th>
                      </tr>
                    </thead>
                    <tbody>
                      {containers.map((c) => (
                        <tr key={c.id}>
                          <td style={styles.td}>#{c.id}</td>
                          <td style={styles.td}>{c.name}</td>
                          <td style={styles.td}>{c.image}</td>
                          <td style={styles.td}>{c.port}</td>
                          <td style={styles.td}>
                            <span style={styles.badge}>{c.status}</span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>

            {/* Panel 4: Jualan AI / Playground */}
            <div style={{ ...styles.card, ...styles.fullWidth }}>
              <h2 style={styles.cardTitle}>🤖 AI Chat Playground (Biaya Rp 1.000 / pesan)</h2>
              <form onSubmit={handleAskAI} style={styles.form}>
                <label style={styles.label}>Prompt / Pertanyaan Anda</label>
                <textarea
                  rows="3"
                  required
                  placeholder="Contoh: Buatkan contoh Dockerfile sederhana untuk aplikasi Node.js"
                  value={prompt}
                  onChange={(e) => setPrompt(e.target.value)}
                  style={styles.textarea}
                />
                <button type="submit" disabled={loading} style={styles.btnPrimary}>
                  {loading ? "Mengirim ke AI..." : "Kirim ke AI (Potong Rp 1.000)"}
                </button>
              </form>

              {aiReply && (
                <div style={styles.replyBox}>
                  <strong>Jawaban AI:</strong>
                  <p style={styles.replyText}>{aiReply}</p>
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

const styles = {
  page: {
    minHeight: "100vh",
    backgroundColor: "#0f172a",
    color: "#f8fafc",
    fontFamily: "system-ui, -apple-system, sans-serif",
    padding: "24px",
  },
  container: {
    maxWidth: "960px",
    margin: "0 auto",
  },
  header: {
    display: "flex",
    justifyContent: "space-between",
    alignItems: "center",
    flexWrap: "wrap",
    gap: "16px",
    marginBottom: "20px",
    paddingBottom: "16px",
    borderBottom: "1px solid #1e293b",
  },
  title: {
    margin: 0,
    fontSize: "26px",
  },
  subtitle: {
    margin: "4px 0 0",
    color: "#94a3b8",
    fontSize: "14px",
  },
  walletBox: {
    backgroundColor: "#1e293b",
    padding: "12px 16px",
    borderRadius: "10px",
    textAlign: "right",
  },
  userEmail: {
    fontSize: "13px",
    color: "#cbd5e1",
  },
  balance: {
    fontSize: "18px",
    fontWeight: "700",
    color: "#38bdf8",
    margin: "4px 0 8px",
  },
  statusBanner: {
    backgroundColor: "#1e293b",
    border: "1px solid #334155",
    padding: "12px 16px",
    borderRadius: "8px",
    marginBottom: "18px",
    fontSize: "14px",
  },
  grid: {
    display: "grid",
    gridTemplateColumns: "repeat(auto-fit, minmax(320px, 1fr))",
    gap: "18px",
  },
  fullWidth: {
    gridColumn: "1 / -1",
  },
  card: {
    backgroundColor: "#1e293b",
    border: "1px solid #334155",
    borderRadius: "12px",
    padding: "20px",
  },
  cardHeaderRow: {
    display: "flex",
    justifyContent: "space-between",
    alignItems: "center",
    marginBottom: "12px",
  },
  cardTitle: {
    margin: "0 0 14px",
    fontSize: "18px",
  },
  tabRow: {
    display: "flex",
    gap: "8px",
    marginBottom: "16px",
  },
  tab: {
    flex: 1,
    padding: "10px",
    borderRadius: "8px",
    border: "1px solid #334155",
    backgroundColor: "#0f172a",
    color: "#94a3b8",
    cursor: "pointer",
  },
  tabActive: {
    flex: 1,
    padding: "10px",
    borderRadius: "8px",
    border: "1px solid #38bdf8",
    backgroundColor: "#0284c7",
    color: "#ffffff",
    fontWeight: "600",
    cursor: "pointer",
  },
  form: {
    display: "flex",
    flexDirection: "column",
    gap: "10px",
  },
  label: {
    fontSize: "13px",
    color: "#cbd5e1",
  },
  input: {
    padding: "10px 12px",
    borderRadius: "8px",
    border: "1px solid #475569",
    backgroundColor: "#0f172a",
    color: "#f8fafc",
    fontSize: "14px",
  },
  textarea: {
    padding: "10px 12px",
    borderRadius: "8px",
    border: "1px solid #475569",
    backgroundColor: "#0f172a",
    color: "#f8fafc",
    fontSize: "14px",
    resize: "vertical",
  },
  btnPrimary: {
    marginTop: "4px",
    padding: "10px 14px",
    borderRadius: "8px",
    border: "none",
    backgroundColor: "#0284c7",
    color: "#ffffff",
    fontWeight: "600",
    fontSize: "14px",
    cursor: "pointer",
  },
  btnSecondary: {
    padding: "6px 12px",
    borderRadius: "6px",
    border: "1px solid #475569",
    backgroundColor: "#0f172a",
    color: "#e2e8f0",
    fontSize: "12px",
    cursor: "pointer",
  },
  muted: {
    color: "#94a3b8",
    fontSize: "14px",
    margin: 0,
  },
  tableWrap: {
    overflowX: "auto",
  },
  table: {
    width: "100%",
    borderCollapse: "collapse",
    fontSize: "14px",
  },
  th: {
    textAlign: "left",
    padding: "10px",
    borderBottom: "1px solid #334155",
    color: "#94a3b8",
  },
  td: {
    padding: "10px",
    borderBottom: "1px solid #1e293b",
  },
  badge: {
    backgroundColor: "#065f46",
    color: "#a7f3d0",
    padding: "3px 8px",
    borderRadius: "999px",
    fontSize: "12px",
  },
  replyBox: {
    marginTop: "14px",
    padding: "14px",
    borderRadius: "8px",
    backgroundColor: "#0f172a",
    border: "1px solid #334155",
  },
  replyText: {
    margin: "8px 0 0",
    whiteSpace: "pre-wrap",
    lineHeight: 1.5,
    color: "#e2e8f0",
  },
};