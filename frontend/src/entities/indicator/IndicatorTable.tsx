import { createColumnHelper, tableFeatures, useTable } from '@tanstack/react-table'
import { Link } from '@tanstack/react-router'
import { Badge } from '@/shared/ui/badge'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/shared/ui/table'
import { hasTarget, type Indicator } from './model'

const features = tableFeatures({})
const helper = createColumnHelper<typeof features, Indicator>()

// Thêm cột mới: khai báo thêm một accessor ở đây.
const columns = helper.columns([
  helper.accessor('code', {
    header: 'Mã',
    cell: (info) => (
      <Link to="/chi-so/$code" params={{ code: info.getValue() }} search={(prev) => prev} className="font-medium underline-offset-4 hover:underline">
        {info.getValue()}
      </Link>
    ),
  }),
  helper.accessor('name', { header: 'Chỉ số' }),
  helper.accessor('comparability', { header: 'So sánh', cell: (info) => <Badge variant="outline">Loại {info.getValue()}</Badge> }),
  helper.accessor('lead_units', { header: 'Chủ trì', cell: (info) => info.getValue().join(', ') }),
  helper.display({
    id: 'target',
    header: 'Chỉ tiêu 2027',
    cell: ({ row }) => (hasTarget(row.original) ? <Badge>Có</Badge> : <Badge variant="none">Chưa lượng hóa</Badge>),
  }),
])

export function IndicatorTable({ data }: { data: Indicator[] }) {
  const table = useTable({ features, columns, data })
  return (
    <div className="rounded-xl border">
      <Table>
        <TableHeader>
          {table.getHeaderGroups().map((group) => (
            <TableRow key={group.id}>
              {group.headers.map((header) => (
                <TableHead key={header.id} className="px-4">
                  {header.isPlaceholder ? null : <table.FlexRender header={header} />}
                </TableHead>
              ))}
            </TableRow>
          ))}
        </TableHeader>
        <TableBody>
          {table.getRowModel().rows.map((row) => (
            <TableRow key={row.id}>
              {row.getAllCells().map((cell) => (
                <TableCell key={cell.id} className="px-4 whitespace-normal">
                  <table.FlexRender cell={cell} />
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
