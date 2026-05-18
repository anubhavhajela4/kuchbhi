"use client";

import {
  Radar,
  RadarChart,
  PolarGrid,
  PolarAngleAxis,
  PolarRadiusAxis,
  ResponsiveContainer,
  Tooltip,
} from "recharts";
import { CategoryScores } from "@/types/comparison";

interface ComparisonRadarChartProps {
  userA: string;
  userB: string;
  scores: CategoryScores;
}

export function ComparisonRadarChart({ userA, userB, scores }: ComparisonRadarChartProps) {
  const data = [
    {
      subject: "Problem Solving",
      A: scores.problemSolving.userA,
      B: scores.problemSolving.userB,
      fullMark: 100,
    },
    {
      subject: "Contest",
      A: scores.contest.userA,
      B: scores.contest.userB,
      fullMark: 100,
    },
    {
      subject: "Consistency",
      A: scores.consistency.userA,
      B: scores.consistency.userB,
      fullMark: 100,
    },
    {
      subject: "Efficiency",
      A: scores.efficiency.userA,
      B: scores.efficiency.userB,
      fullMark: 100,
    },
    {
      subject: "Learning Depth",
      A: scores.learningDepth.userA,
      B: scores.learningDepth.userB,
      fullMark: 100,
    },
    {
      subject: "Growth",
      A: scores.growth.userA,
      B: scores.growth.userB,
      fullMark: 100,
    },
  ];

  interface TooltipPayloadItem {
    value: number;
    name: string;
    payload: {
      subject: string;
      A: number;
      B: number;
    };
  }

  const CustomTooltip = ({ active, payload }: { active?: boolean; payload?: TooltipPayloadItem[] }) => {
    if (active && payload && payload.length) {
      return (
        <div className="bg-[#0e0e0e]/95 border border-white/5 rounded-xl p-4 shadow-xl backdrop-blur-md">
          <p className="font-bold text-white mb-2">{payload[0].payload.subject}</p>
          <div className="space-y-1">
            <p className="text-primary text-xs">
              <span className="font-semibold">{userA}:</span> {payload[0].value} pts
            </p>
            <p className="text-secondary text-xs">
              <span className="font-semibold">{userB}:</span> {payload[1].value} pts
            </p>
          </div>
        </div>
      );
    }
    return null;
  };

  return (
    <div className="w-full h-[320px] md:h-[360px]">
      <ResponsiveContainer width="100%" height="100%">
        <RadarChart cx="50%" cy="50%" outerRadius="70%" data={data}>
          <PolarGrid stroke="rgba(255,255,255,0.05)" />
          <PolarAngleAxis 
            dataKey="subject" 
            tick={{ fill: "rgba(255,255,255,0.4)", fontSize: 10, fontWeight: "bold" }} 
          />
          <PolarRadiusAxis angle={30} domain={[0, 100]} tick={false} axisLine={false} />
          
          <Tooltip content={<CustomTooltip />} />
          
          <Radar
            name={userA}
            dataKey="A"
            stroke="#adc6ff" // primary
            fill="#adc6ff"
            fillOpacity={0.2}
          />
          <Radar
            name={userB}
            dataKey="B"
            stroke="#ddb7ff" // secondary
            fill="#ddb7ff"
            fillOpacity={0.2}
          />
        </RadarChart>
      </ResponsiveContainer>
    </div>
  );
}
