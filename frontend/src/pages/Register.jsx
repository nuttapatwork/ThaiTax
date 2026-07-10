import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Coins, UserPlus } from "lucide-react";
import { useAuth } from "../context/AuthContext";
import { Button, Input, Card } from "../components/ui/Primitives";

export default function Register() {
  const { doRegister, loading, error } = useAuth();
  const navigate = useNavigate();
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const handleSubmit = async (e) => {
    e.preventDefault();
    const ok = await doRegister(email, password, fullName);
    if (ok) navigate("/");
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-canvas-light dark:bg-canvas-dark px-4">
      <div className="w-full max-w-sm">
        <div className="flex flex-col items-center mb-8">
          <div className="w-12 h-12 rounded-xl bg-brand flex items-center justify-center mb-3">
            <Coins size={22} className="text-gold" />
          </div>
          <h1 className="font-display text-2xl font-semibold">สร้างบัญชีใหม่</h1>
          <p className="text-sm text-muted-light dark:text-muted-dark mt-1">เริ่มบันทึกและวางแผนภาษีของคุณ</p>
        </div>

        <Card>
          <form onSubmit={handleSubmit} className="space-y-4">
            <Input label="ชื่อ-นามสกุล" required value={fullName} onChange={(e) => setFullName(e.target.value)} />
            <Input
              label="อีเมล"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@example.com"
            />
            <Input
              label="รหัสผ่าน (อย่างน้อย 8 ตัวอักษร)"
              type="password"
              required
              minLength={8}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
            />
            {error && <p className="text-sm text-expense">{error}</p>}
            <Button type="submit" className="w-full" disabled={loading}>
              <UserPlus size={16} />
              {loading ? "กำลังสมัครสมาชิก..." : "สมัครสมาชิก"}
            </Button>
          </form>
        </Card>

        <p className="text-center text-sm text-muted-light dark:text-muted-dark mt-5">
          มีบัญชีอยู่แล้ว?{" "}
          <Link to="/login" className="text-brand dark:text-brand-200 font-medium hover:underline">
            เข้าสู่ระบบ
          </Link>
        </p>
      </div>
    </div>
  );
}
