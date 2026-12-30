import { type ColumnDef } from "@tanstack/react-table";
import { useEffect, useState } from "react";
import { Button, Modal } from "react-bootstrap";
import Form from "react-bootstrap/Form";

import DataTable from "@/components/DataTable";

import { GetAllAutofillWord } from "@bindings/services/comicservice";
import type { AutofillWord } from "@bindings/store/models";

type AutofillWordDetailProps = {
    word: AutofillWord | null;
    show: boolean;
    editable: boolean;
    hideFunc: () => void;
};

function AutofillWordDetail({ word, show, editable, hideFunc }: Readonly<AutofillWordDetailProps>) {
    function saveChange() {
        console.log("This method is not implemented.");
    }

    return (
        <Modal show={show} onHide={hideFunc} aria-labelledby="autofill-word-details-title" centered>
            <Modal.Header closeButton>
                <Modal.Title id="autofill-word-details-title">Details</Modal.Title>
            </Modal.Header>

            <Modal.Body className="text-start">
                <Form id="autofill-word-details-form" onSubmit={saveChange}>
                    <Form.Group className="mb-3">
                        <Form.Label>ID</Form.Label>
                        <Form.Control value={word?.id ?? ""} disabled />
                    </Form.Group>
                    <Form.Group className="mb-3">
                        <Form.Label>Word</Form.Label>
                        <Form.Control value={word?.word ?? ""} disabled={!editable} />
                    </Form.Group>
                    <Form.Group>
                        <Form.Label>Category</Form.Label>
                        <Form.Control value={word?.category ?? ""} disabled={!editable} />
                    </Form.Group>
                </Form>
            </Modal.Body>

            <Modal.Footer>
                <Button variant="primary" onClick={saveChange} disabled={!editable}>
                    Save
                </Button>

                <Button variant="secondary" onClick={hideFunc}>
                    Close
                </Button>
            </Modal.Footer>
        </Modal>
    );
}

// ------------------------------------------------------------------------

const columnDef: ColumnDef<AutofillWord>[] = [
    { accessorKey: "word", header: "Word" },
    { accessorKey: "category", header: "Category" },
];

const columnClass: string[] = ["w-65", "w-35"];

export default function AutofillView() {
    const [data, setData] = useState<AutofillWord[]>([]);
    const [selectedWord, setSelectedWord] = useState<AutofillWord | null>(null);

    useEffect(() => {
        void GetAllAutofillWord().then((resp: AutofillWord[]) => {
            setData(resp);
        });
    }, []);

    return (
        <div id="Autofill-Panel" className="mt-2 mx-5">
            <h5 className="mb-4">Autofill Setting</h5>

            <DataTable
                columns={columnDef}
                headerClassName={columnClass}
                data={data}
                onRowDoubleClick={setSelectedWord}
            />

            <AutofillWordDetail
                key={selectedWord?.id ?? "none"}
                editable={false}
                word={selectedWord}
                show={selectedWord !== null}
                hideFunc={() => setSelectedWord(null)}
            />
        </div>
    );
}
