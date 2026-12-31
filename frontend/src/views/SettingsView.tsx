import { useState } from "react";
import { Button, Card, ListGroup } from "react-bootstrap";

import type { ModalControl } from "@/controls/ModalControl";
import UnwantedWordsModal from "@/features/UnwantedWordsModal";
import { RevealDatabaseFile } from "@bindings/services/comicservice";

type SettingsViewProps = {
    /** Modal State to control display which dialog. */
    modalController: ModalControl;
};

/** View for application settings. */
export default function SettingsView({ modalController }: Readonly<SettingsViewProps>) {
    const [showUnwantedWords, setShowUnwantedWords] = useState(false);

    /** Open the database file location in the system file explorer, showing an error modal on failure. */
    function handleRevealDatabase() {
        RevealDatabaseFile().catch((err) => {
            modalController.showErr(String(err));
        });
    }

    return (
        <div id="Settings-Panel" className="mt-2 mx-5">
            <h5 className="mb-4">Settings</h5>

            <Card className="mb-3 w-75 mx-auto">
                <Card.Header as="h5" className="text-start text-decoration-underline">
                    General
                </Card.Header>

                <ListGroup variant="flush">
                    <ListGroup.Item className="d-flex justify-content-between align-items-center">
                        <div className="text-start me-2">
                            <h5 className="mb-2">Reveal database file location</h5>
                            <p className="mb-0 text-muted fw-light">Reveal Database File using.</p>
                        </div>
                        <Button variant="outline-info" className="text-nowrap" onClick={handleRevealDatabase}>
                            Reveal
                        </Button>
                    </ListGroup.Item>
                    <ListGroup.Item className="d-flex justify-content-between align-items-center">
                        <div className="text-start me-2">
                            <h5 className="mb-2">Manage unwanted words</h5>
                            <p className="mb-0 text-muted fw-light">Words removed when creating wrapped folders.</p>
                        </div>
                        <Button
                            variant="outline-info"
                            className="text-nowrap"
                            onClick={() => setShowUnwantedWords(true)}>
                            Manage
                        </Button>
                    </ListGroup.Item>
                </ListGroup>
            </Card>

            <UnwantedWordsModal
                show={showUnwantedWords}
                dispose={() => setShowUnwantedWords(false)}
                modalController={modalController}
            />
        </div>
    );
}
