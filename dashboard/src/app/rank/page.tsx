"use client";

import { useEffect, useState } from "react";
import { apiFetch } from "@/lib/auth";

interface ForgeMe {
  user_id: string;
  attributes: Array<{
    key: string;
    value: number;
    level: number;
    title: string;
  }>;
}

interface LeaderboardEntry {
  user_id: string;
  total_points: number;
  level: number;
  title: string;
}

export default function RankPage() {
  const [me, setMe] = useState<ForgeMe | null>(null);
  const [leaderboard, setLeaderboard] = useState<LeaderboardEntry[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchData = async () => {
      try {
        const [meRes, lbRes] = await Promise.all([
          apiFetch("/api/v1/forge/me"),
          apiFetch("/api/v1/forge/leaderboard")
        ]);

        if (meRes.ok) {
          const meData = await meRes.json();
          setMe(meData);
        }

        if (lbRes.ok) {
          const lbData = await lbRes.json();
          setLeaderboard(lbData.entries || []);
        }
      } catch (err) {
        console.error("Erro ao carregar dados:", err);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, []);

  if (loading) {
    return <div className="p-6">Carregando...</div>;
  }

  return (
    <div className="p-6 space-y-6">
      <h1 className="text-2xl font-bold">IonForge - Ranking</h1>

      {me && (
        <div className="bg-blue-50 p-4 rounded-lg">
          <h2 className="text-xl font-semibold mb-2">Seu Perfil</h2>
          <div className="grid grid-cols-2 gap-4">
            {me.attributes.map((attr) => (
              <div key={attr.key} className="bg-white p-3 rounded shadow">
                <div className="font-semibold">{attr.key}</div>
                <div className="text-sm text-gray-600">
                  Nível {attr.level} • {attr.value} pontos
                </div>
                <div className="text-xs text-blue-600 mt-1">{attr.title}</div>
              </div>
            ))}
          </div>
        </div>
      )}

      <div>
        <h2 className="text-xl font-semibold mb-3">Leaderboard</h2>
        <div className="space-y-2">
          {leaderboard.map((entry, idx) => (
            <div
              key={entry.user_id}
              className="bg-white p-3 rounded shadow flex justify-between items-center"
            >
              <div>
                <span className="font-bold mr-2">#{idx + 1}</span>
                <span className="text-sm text-gray-600">
                  Nível {entry.level} • {entry.title}
                </span>
              </div>
              <div className="text-right">
                <div className="font-semibold">{entry.total_points} pts</div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
