import {
    type ColumnDef,
    flexRender,
    getCoreRowModel,
    getFilteredRowModel,
    getPaginationRowModel,
    useReactTable,
} from "@tanstack/react-table";
import type { ReactNode } from "react";
import { useState } from "react";
import { Button, Form, Table } from "react-bootstrap";

interface DataTableProps<DataT> {
    /** Column definition for data table. */
    columns: ColumnDef<DataT>[];
    /** Custom headers for data table. */
    headerClassName?: string[];
    /** Additional classes for the table element. */
    tableClassName?: string;
    /** Optional action displayed beside the search field. */
    searchBarRightSlot?: ReactNode;
    /** Data for past inputted value in database. */
    data: DataT[];
    /** Optional handler invoked when a row is double-clicked. */
    onRowDoubleClick?: (row: DataT) => void;
}

/** Reusable searchable, paginated data table component. */
export default function DataTable<DataT>({
    columns,
    headerClassName,
    tableClassName,
    searchBarRightSlot,
    data,
    onRowDoubleClick,
}: Readonly<DataTableProps<DataT>>) {
    const [globalFilter, setGlobalFilter] = useState("");

    const table = useReactTable({
        data,
        columns,
        getCoreRowModel: getCoreRowModel(),
        getPaginationRowModel: getPaginationRowModel(),
        getFilteredRowModel: getFilteredRowModel(),
        globalFilterFn: "includesString",
        onGlobalFilterChange: setGlobalFilter,
        state: { globalFilter },
    });

    return (
        <>
            <div className="pb-4 d-flex align-items-center gap-2">
                <Form.Control
                    className="flex-grow-1"
                    value={table.getState().globalFilter}
                    onChange={(e) => table.setGlobalFilter(String(e.target.value))}
                    placeholder="Search..."
                />
                {searchBarRightSlot}
            </div>

            <Table striped bordered hover variant="dark" className={tableClassName}>
                <thead>
                    {table.getHeaderGroups().map((headerGroup) => (
                        <tr key={headerGroup.id} className="text-start">
                            {headerGroup.headers.map((header, idx) => {
                                return (
                                    <th
                                        key={header.id}
                                        className={headerClassName === undefined ? "" : headerClassName[idx]}>
                                        {header.isPlaceholder
                                            ? null
                                            : flexRender(header.column.columnDef.header, header.getContext())}
                                    </th>
                                );
                            })}
                        </tr>
                    ))}
                </thead>
                <tbody>
                    {table.getRowModel().rows?.length ? (
                        table.getRowModel().rows.map((row) => (
                            <tr
                                key={row.id}
                                data-state={row.getIsSelected() && "selected"}
                                className="text-start"
                                onDoubleClick={() => onRowDoubleClick?.(row.original)}>
                                {row.getVisibleCells().map((cell) => (
                                    <td key={cell.id}>{flexRender(cell.column.columnDef.cell, cell.getContext())}</td>
                                ))}
                            </tr>
                        ))
                    ) : (
                        <tr>
                            <td colSpan={columns.length} className="h-24 text-center">
                                No results.
                            </td>
                        </tr>
                    )}
                </tbody>
            </Table>

            <div className="my-2 d-flex justify-content-center">
                <Button
                    variant="outline-light"
                    size="sm"
                    className="mx-2"
                    onClick={() => table.previousPage()}
                    disabled={!table.getCanPreviousPage()}>
                    {"<"}
                </Button>

                <div className="align-items-center m-1">
                    {table.getState().pagination.pageIndex + 1}/{table.getPageCount()}
                </div>

                <Button
                    variant="outline-light"
                    size="sm"
                    className="mx-2"
                    onClick={() => table.nextPage()}
                    disabled={!table.getCanNextPage()}>
                    {">"}
                </Button>
            </div>
        </>
    );
}
