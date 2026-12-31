import "@/features/UnwantedWordsModal.css";

import { type ColumnDef } from "@tanstack/react-table";
import { useCallback, useEffect, useMemo, useState } from "react";
import { Button, Form, Modal } from "react-bootstrap";

import DataTable from "@/components/DataTable";
import type { ModalControl } from "@/controls/ModalControl";
import type { UnwantedWordsResp } from "@bindings/services";
import { DeleteUnwantedWord, FindAllUnwantedWords, InsertUnwantedWord } from "@bindings/services/comicservice";

interface UnwantedWordColumnProps {
    /** Whether row delete actions are temporarily disabled. */
    isDisabled: boolean;
    /** Callback invoked with the word to delete when a row's Delete button is clicked. */
    onDelete: (word: string) => Promise<void> | void;
}

/**
 * Create column definitions for the unwanted words table, including a Delete
 * action column and a Word value column.
 */
const createUnwantedWordColumns = ({ isDisabled, onDelete }: UnwantedWordColumnProps): ColumnDef<string>[] => [
    {
        id: "actions",
        header: "",
        cell: ({ row }) => (
            <Button variant="danger" size="sm" disabled={isDisabled} onClick={() => void onDelete(row.original)}>
                Delete
            </Button>
        ),
    },
    { id: "word", header: "Word", accessorFn: (word) => word },
];

type UnwantedWordsModalProps = {
    /** Modal State to control display which dialog. */
    modalController: ModalControl;

    /** Indicate this modal is shown or not. */
    show: boolean;

    /** Function to dispose this modal. */
    dispose: () => void;
};

/** Modal for managing unwanted folder words. */
export default function UnwantedWordsModal({ modalController, show, dispose }: Readonly<UnwantedWordsModalProps>) {
    const [unwantedWords, setUnwantedWords] = useState<string[]>([]);
    const [isEditing, setIsEditing] = useState(false);

    const [isAddingWord, setIsAddingWord] = useState(false);
    const [newWord, setNewWord] = useState("");

    /** Fetch all unwanted words from the backend and update table state, showing errors via modalController. */
    const loadData = useCallback(() => {
        // Set unwanted words from resp
        FindAllUnwantedWords()
            .then((resp: UnwantedWordsResp) => {
                if (resp.ErrorMsg !== "") {
                    modalController.showErr(resp.ErrorMsg);
                    setUnwantedWords([]);
                    return;
                }
                setUnwantedWords(resp.UnwantedWords);
            })
            .catch((err) => {
                modalController.showErr(String(err));
                setUnwantedWords([]);
            });
    }, [modalController]);

    /** Delete the specified unwanted word via the backend, reload the list, and show status via modalController. */
    const handleDeleteWord = useCallback(
        (word: string) => {
            modalController.loading();
            setIsEditing(true);

            DeleteUnwantedWord(word)
                .then((errorMessage) => {
                    if (errorMessage !== "") {
                        modalController.showErr(errorMessage);
                        return;
                    }

                    loadData();
                    modalController.complete();
                })
                .catch((err) => modalController.showErr(String(err)))
                .finally(() => setIsEditing(false));
        },
        [modalController],
    );

    // Load data when modal opens
    useEffect(() => {
        // Only load data when modal open, not close modal
        if (show) {
            loadData();
        }
    }, [loadData, show]);

    /**
     * Trim and submit the new unwanted word to the backend, then refresh the list
     * and reset the add-word modal state.
     */
    function handleAddWord() {
        // Load new word
        const word = newWord.trim();

        // Ensure word is not empty
        if (word === "") {
            return;
        }

        // Start perform add word operation
        modalController.loading();

        InsertUnwantedWord(word)
            .then((resp) => {
                // No error
                if (resp === "") {
                    modalController.closeAll();

                    // Reload data
                    loadData();
                } else {
                    modalController.showErr(resp);
                }
            })
            .catch((err) => modalController.showErr(err))
            .finally(() => {
                setIsAddingWord(false);
                setNewWord("");
            });
    }

    const unwantedWordColumns = useMemo(
        () =>
            createUnwantedWordColumns({
                isDisabled: isEditing,
                onDelete: handleDeleteWord,
            }),
        [handleDeleteWord, isEditing],
    );

    return (
        <>
            <Modal
                show={show}
                onHide={dispose}
                dialogClassName="unwanted-words-modal"
                aria-labelledby="unwanted-words-modal-title"
                centered>
                <Modal.Header closeButton>
                    <Modal.Title id="unwanted-words-modal-title">Manage unwanted words</Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <DataTable
                        columns={unwantedWordColumns}
                        data={unwantedWords}
                        tableClassName="align-middle unwanted-words-table"
                        searchBarRightSlot={
                            <Button
                                className="flex-shrink-0"
                                variant="success"
                                disabled={isEditing}
                                onClick={() => setIsAddingWord(true)}>
                                Add Word
                            </Button>
                        }
                    />
                </Modal.Body>
            </Modal>

            <Modal
                show={isAddingWord}
                onHide={() => {
                    setIsAddingWord(false);
                    setNewWord("");
                }}
                size="sm"
                aria-labelledby="add-unwanted-word-modal-title"
                centered>
                <Modal.Header closeButton>
                    <Modal.Title id="add-unwanted-word-modal-title">Add unwanted word</Modal.Title>
                </Modal.Header>
                <Modal.Body>
                    <Form.Control
                        autoFocus
                        aria-label="New unwanted word"
                        value={newWord}
                        onChange={(event) => setNewWord(event.target.value)}
                        placeholder="Enter a word"
                    />
                </Modal.Body>
                <Modal.Footer>
                    <Button variant="success" disabled={newWord.trim() === ""} onClick={handleAddWord}>
                        Add
                    </Button>
                    <Button
                        type="button"
                        variant="secondary"
                        onClick={() => {
                            setIsAddingWord(false);
                            setNewWord("");
                        }}>
                        Cancel
                    </Button>
                </Modal.Footer>
            </Modal>
        </>
    );
}
