import { useEffect, useState } from "react";
import { Button, Card } from "react-bootstrap";
import ListGroup from "react-bootstrap/ListGroup";

import FolderSelector from "@/components/FolderSelector";
import { ConfirmModal } from "@/components/modal";
import { type ModalControl } from "@/controls/ModalControl";
import type { AutomationResp } from "@bindings/services";
import {
    AutoGenerateXML,
    DeleteEmptyDirectories,
    FlattenFolderStructure,
    FormatFoldersName,
    GetComicFolder,
    RenameCbzToZip,
} from "@bindings/services/comicservice";
import type { CancellablePromise } from "@wailsio/runtime";

/** Callback representing a dangerous action to run after confirmation. */
type DangerousFunction = () => void;

type AutomationActionItemProps = {
    /** Title of this action. Required. */
    title: string;
    /** Description of this action. Required. */
    description: string;
    /** Text of action button. Required. */
    buttonText: string;
    /** Optional extra class name for button. */
    buttonClassName?: string;

    // ----------------------------------------
    // Usage for wails function to typescript onclick

    /** Modal State to control display which dialog. */
    modalController: ModalControl;

    /** Request confirmation before running the action. When provided, marks the action as dangerous. */
    onRequestConfirm?: (action: DangerousFunction) => void;

    /** Target directory path. */
    targetDir: string;

    /** Wails binding function for call automation job. */
    wailsFunc: (targetDir: string) => CancellablePromise<AutomationResp>;
};

/** Element for item in automation action list. */
function AutomationActionItem(props: Readonly<AutomationActionItemProps>) {
    const isDanger = props.onRequestConfirm !== undefined;

    function handleClick() {
        // Ensure wails function is defined, otherwise do nothing
        if (props.wailsFunc === undefined) {
            return;
        }

        // Ensure directory is not empty
        if (props.targetDir.trim() === "") {
            props.modalController.showErr("Please select a target folder first.");
            return;
        }

        // Defer execution to the confirmation modal for dangerous actions
        if (props.onRequestConfirm) {
            props.onRequestConfirm(runAction);
            return;
        }

        runAction();
    }

    function runAction() {
        props.modalController.loading();

        props
            .wailsFunc(props.targetDir)
            .then((resp) => {
                console.log(JSON.stringify(resp, null, 4));

                // Check if any error occur
                if (resp.errorMessage !== "") {
                    props.modalController.showErr(resp.errorMessage);
                    return;
                }

                // Otherwise, show complete dialog
                props.modalController.complete();
            })
            .catch((err) => {
                props.modalController.showErr(err);
            });
    }

    return (
        <ListGroup.Item className="d-flex justify-content-between align-items-center">
            <div className="text-start me-2">
                <h5 className="mb-2">
                    <span>{props.title}</span>
                    {isDanger && <span className="text-danger ms-2">{"\u26A0\uFE0E"}</span>}
                </h5>
                <p className="mb-0 text-muted fw-light">{props.description}</p>
            </div>
            <Button
                variant={isDanger ? "danger" : "outline-info"}
                className={"text-nowrap " + (props.buttonClassName ?? "")}
                disabled={props.targetDir.trim() === ""}
                onClick={handleClick}>
                {props.buttonText ?? "run"}
            </Button>
        </ListGroup.Item>
    );
}

type AutomationState = {
    /** The Directory Absolute Path selected by User. */
    directory: string;
};

type AutomationViewProps = {
    /** Modal State to control display which dialog. */
    modalController: ModalControl;
};

/** View for automation jobs. */
export default function AutomationView({ modalController }: Readonly<AutomationViewProps>) {
    /** Default directory for comic folder. */
    const [comicFolder, setComicFolder] = useState<string | undefined>(undefined);

    const [state, setState] = useState<AutomationState>({
        directory: "",
    });

    const [pendingFunc, setPendingFunc] = useState<DangerousFunction | null>(null);

    useEffect(() => {
        void GetComicFolder().then((dir: string) => setComicFolder(dir));
    }, []);

    /**
     * Function for dangerous action, asking confirmation from user before process.
     * This will store a dangerous action as pending so the confirmation modal opens before it runs.
     *
     * @param func the dangerous function that will be run after the user confirms
     */
    function requestConfirmInParent(func: DangerousFunction) {
        setPendingFunc(() => func);
    }

    return (
        <div id="Automation-Panel" className="mt-2 mx-5">
            <h5 className="mb-4">Automation</h5>

            {/* Folder Chooser */}
            <FolderSelector
                id="automation-folder-select"
                className="mb-3 w-75 mx-auto"
                label="Target Folder"
                buttonId="btn-select-automation-folder"
                directory={state.directory}
                setDirectory={(str) => setState({ ...state, directory: str })}
                defaultDirectory={comicFolder}
            />

            {/* Action Group */}
            <Card className="mb-3 w-75 mx-auto">
                <Card.Header as="h5" className="text-start text-decoration-underline">
                    Pre-Process
                </Card.Header>

                <ListGroup variant="flush">
                    <AutomationActionItem
                        title="Rename .cbz to .zip"
                        description="Scan and rename all .cbz files in the selected directory to .zip."
                        buttonText="Run"
                        modalController={modalController}
                        targetDir={state.directory}
                        wailsFunc={RenameCbzToZip}
                    />

                    <AutomationActionItem
                        title="Format folder names"
                        description="Format all comic folder to standard name."
                        buttonText="Run"
                        modalController={modalController}
                        targetDir={state.directory}
                        wailsFunc={FormatFoldersName}
                    />

                    <AutomationActionItem
                        title="Generate Comicinfo.xml"
                        description="This will help you to auto generate ComicInfo.xml as possible. This will only add value if file is already exist."
                        buttonText="Generate"
                        modalController={modalController}
                        targetDir={state.directory}
                        wailsFunc={AutoGenerateXML}
                    />
                </ListGroup>
            </Card>

            <Card className="mb-3 w-75 mx-auto">
                <Card.Header as="h5" className="text-start">
                    <span className="text-decoration-underline">File System</span>
                    <span className="text-danger ms-2">{"\u26A0\uFE0E"}</span>
                </Card.Header>

                <ListGroup variant="flush">
                    <AutomationActionItem
                        title="Flatten folder structure"
                        description="Remove unnecessary nested layer in target folder."
                        onRequestConfirm={requestConfirmInParent}
                        buttonText="Run"
                        modalController={modalController}
                        targetDir={state.directory}
                        wailsFunc={FlattenFolderStructure}
                    />

                    <AutomationActionItem
                        title="Delete empty folders"
                        description="Delete all empty folders in the target folder, including the target folder itself if it becomes empty."
                        onRequestConfirm={requestConfirmInParent}
                        buttonText="Delete"
                        modalController={modalController}
                        targetDir={state.directory}
                        wailsFunc={DeleteEmptyDirectories}
                    />
                </ListGroup>
            </Card>

            <ConfirmModal
                show={pendingFunc !== null}
                onConfirm={() => {
                    const func = pendingFunc; // Capture reference before clearing state
                    setPendingFunc(null); // Close modal
                    func?.(); // Run confirmed action
                }}
                onCancel={() => setPendingFunc(null)}
            />
        </div>
    );
}
