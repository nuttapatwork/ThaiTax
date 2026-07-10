import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Coins, LogIn } from "lucide-react";
import { useAuth } from "../context/AuthContext";
import { Button, Input, Card } from "../components/ui/Primitives";

export default function Login() {
  const { doLogin, loading, error } = useAuth();
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const handleSubmit = async (e) => {
    e.preventDefault();
    const ok = await doLogin(email, password);
    if (ok) navigate("/");
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-canvas-light dark:bg-canvas-dark px-4">
      <div className="w-full max-w-sm">
        <div className="flex flex-col items-center mb-8">
          <div className="w-12 h-12 rounded-xl bg-brand flex items-center justify-center mb-3">
            <Coins size={22} className="text-gold" />
          </div>
          <h1 className="font-display text-2xl font-semibold">ภาษีของฉัน</h1>
          <p className="text-sm text-muted-light dark:text-muted-dark mt-1">
            บันทึกรายรับ-รายจ่าย วางแผนภาษีได้ในที่เดียว
          </p>
        </div>

        <Card>
          <form onSubmit={handleSubmit} className="space-y-4">
            <Input
              label="อีเมล"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@example.com"
            />
            <Input
              label="รหัสผ่าน"
              type="password"
              required
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
            />
            {error && <p className="text-sm text-expense">{error}</p>}
            <Button type="submit" className="w-full" disabled={loading}>
              <LogIn size={16} />
              {loading ? "กำลังเข้าสู่ระบบ..." : "เข้าสู่ระบบ"}
            </Button>
          </form>
        </Card>

        <p className="text-center text-sm text-muted-light dark:text-muted-dark mt-5">
          ยังไม่มีบัญชี?{" "}
          <Link to="/register" className="text-brand dark:text-brand-200 font-medium hover:underline">
            สมัครสมาชิก
          </Link>
        </p>
      </div>
    </div>
  );
}
