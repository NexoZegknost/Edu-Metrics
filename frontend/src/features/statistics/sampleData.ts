/**
 * Dữ liệu MẪU để minh họa phân tích khi chưa có số liệu thật trong kho.
 * Sinh tất định (cùng hạt giống cho cùng kết quả), tên đơn vị là "Xã 01"... để không nhầm với số liệu thật.
 */
import type { Count } from '@/entities/stats'

/** Bộ sinh số giả ngẫu nhiên mulberry32. */
export function rng(seed: number) {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6d2b79f5) >>> 0
    let t = a
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

function normal(r: () => number) {
  const u = Math.max(r(), 1e-12)
  return Math.sqrt(-2 * Math.log(u)) * Math.cos(2 * Math.PI * r())
}

const COMMUNES = 24
export const communeLabels = Array.from({ length: COMMUNES }, (_, i) => `Xã ${String(i + 1).padStart(2, '0')}`)

/** Tỷ lệ học sinh hoàn thành chương trình theo xã, hai năm học liên tiếp. */
export function sampleCommuneCounts(seed = 7): { before: Count[]; after: Count[] } {
  const r = rng(seed)
  const before: Count[] = []
  const after: Count[] = []
  communeLabels.forEach((label, i) => {
    const size = Math.round(Math.exp(5 + 3 * r())) // khoảng 150 đến 3.000 học sinh
    let p = 0.93 + 0.015 * normal(r)
    if (i === 4) p = 0.84 // xã khó khăn thật sự
    if (i === 17) p = 0.985
    const p2 = Math.min(0.995, p + 0.006 + 0.01 * normal(r))
    const size2 = Math.round(size * (0.97 + 0.06 * r()))
    before.push({ label, numerator: Math.round(size * Math.min(p, 0.999)), denominator: size })
    after.push({ label, numerator: Math.round(size2 * p2), denominator: size2 })
  })
  return { before, after }
}

/** Năm chỉ số theo xã để phân tích tương quan. */
export function sampleCorrelationVariables(seed = 11) {
  const r = rng(seed)
  const teacher: number[] = []
  const exam: number[] = []
  const rooms: number[] = []
  const schools: number[] = []
  const dropout: number[] = []
  for (let i = 0; i < COMMUNES; i++) {
    const quality = normal(r)
    teacher.push(+(88 + 4 * quality + 2 * normal(r)).toFixed(1))
    exam.push(+(6.2 + 0.35 * quality + 0.25 * normal(r)).toFixed(2))
    rooms.push(+(85 + 5 * normal(r)).toFixed(1))
    schools.push(+(70 + 6 * quality + 5 * normal(r)).toFixed(1))
    dropout.push(+Math.max(0.1, 1.2 - 0.3 * quality + 0.2 * normal(r)).toFixed(2))
  }
  return [
    { name: 'Giáo viên đạt chuẩn (%)', values: teacher },
    { name: 'Điểm thi TN THPT bình quân', values: exam },
    { name: 'Phòng học kiên cố (%)', values: rooms },
    { name: 'Trường đạt chuẩn QG (%)', values: schools },
    { name: 'Bỏ học THCS (%)', values: dropout },
  ]
}

/** Chuỗi năm của cấp tỉnh: một chỉ số thuận và một chỉ số nghịch. */
export const sampleSeries = {
  positive: {
    name: 'Tỷ lệ trường đạt chuẩn quốc gia',
    unit: '%',
    target: 85,
    inverse: false,
    points: [
      { x: 2020, y: 66.8 },
      { x: 2021, y: 69.1 },
      { x: 2022, y: 70.4 },
      { x: 2023, y: 73.9 },
      { x: 2024, y: 75.2 },
      { x: 2025, y: 77.6 },
    ],
  },
  inverse: {
    name: 'Tỷ lệ học sinh THCS bỏ học',
    unit: '%',
    target: 0.5,
    inverse: true,
    points: [
      { x: 2020, y: 1.42 },
      { x: 2021, y: 1.35 },
      { x: 2022, y: 1.12 },
      { x: 2023, y: 1.04 },
      { x: 2024, y: 0.86 },
      { x: 2025, y: 0.79 },
    ],
  },
} as const

/** So sánh với bình quân ĐBSCL và cả nước. */
export const sampleBenchmarks = [
  { name: 'Huy động trẻ 5 tuổi ra lớp', local: 98.6, region: 98.9, national: 99.4 },
  { name: 'Hoàn thành chương trình tiểu học', local: 97.2, region: 96.8, national: 98.1 },
  { name: 'Tốt nghiệp THPT', local: 98.9, region: 98.6, national: 99.2 },
  { name: 'Giáo viên đạt chuẩn trình độ', local: 89.5, region: 87.1, national: 91.6 },
  { name: 'Trường đạt chuẩn quốc gia', local: 77.6, region: 72.3, national: 79.8 },
  { name: 'Phòng học kiên cố', local: 86.4, region: 84.9, national: 90.2 },
  { name: 'Bỏ học THCS (chỉ số nghịch)', local: 0.79, region: 1.21, national: 0.68, inverse: true },
]

/** Tỷ lệ xếp loại học lực theo cấp học (%). */
export const sampleGrades = {
  levels: ['Tiểu học', 'THCS', 'THPT'],
  series: [
    { name: 'Tốt', values: [41.2, 28.7, 33.5] },
    { name: 'Khá', values: [36.5, 40.3, 42.1] },
    { name: 'Đạt', values: [21.1, 28.4, 22.6] },
    { name: 'Chưa đạt', values: [1.2, 2.6, 1.8] },
  ],
}

/** Tỷ lệ chỉ số đạt theo nhóm A–G (%). */
export const sampleRadar = {
  axes: ['A. Tiếp cận, công bằng', 'B. Kết quả học tập', 'C. Mũi nhọn, năng lực số', 'D. Đội ngũ', 'E. Cơ sở vật chất', 'F. Quản trị, CĐS', 'G. Phẩm chất, sức khỏe'],
  series: [
    { name: 'Tỉnh', values: [83, 67, 50, 75, 60, 80, 71] },
    { name: 'Bình quân ĐBSCL', values: [78, 62, 45, 70, 58, 66, 69] },
    { name: 'Bình quân cả nước', values: [88, 75, 62, 80, 72, 78, 76] },
  ],
}
