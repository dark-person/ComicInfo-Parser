import { useEffect, useState } from "react";
import { Button } from "react-bootstrap";

import FolderSelector from "@/components/FolderSelector";
import { type ModalControl } from "@/controls/ModalControl";
import ListGroup from "react-bootstrap/ListGroup";

import { AutoGenerateXML, FormatFoldersName, GetComicFolder, RenameCbzToZip } from "@bindings/services/comicservice";

type AutomationActionItemProps = {
    /** Title of this action. Required. */
    title: string;
    /** Description of this action. Required. */
    description: string;
    /** Text of action button. Required. */
    buttonText: string;
    /** Indicate this action is danger action, change button look if true. */
    isDanger?: boolean;
    /** Indicate whether the action button is disabled. */
    disabled?: boolean;
    /** Optional extra class name for button. */
    buttonClassName?: string;
    /** Action when button is clicked. */
    onClick?: () => void;
};

/** Element for item in automation action list. */
function AutomationActionItem(props: Readonly<AutomationActionItemProps>) {
    return (
        <ListGroup.Item className="d-flex justify-content-between align-items-center">
            <div className="text-start me-2">
                <h5 className="mb-2">{props.title}</h5>
                <p className="mb-0 text-muted fw-light">{props.description}</p>
            </div>
            <Button
                variant={props.isDanger ? "danger" : "outline-info"}
                className={"text-nowrap " + (props.buttonClassName ?? "")}
                disabled={props.disabled}
                onClick={props.onClick}>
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

    useEffect(() => {
        void GetComicFolder().then((dir: string) => setComicFolder(dir));
    }, []);

    function startAutoGenerateComicinfo() {
        if (state.directory.trim() === "") {
            modalController.showErr("Please select a target folder first.");
            return;
        }

        modalController.loading();

        AutoGenerateXML(state.directory)
            .then((resp) => {
                console.log(JSON.stringify(resp, null, 4));

                // Check if any error occur
                if (resp.errorMessage !== "") {
                    modalController.showErr(resp.errorMessage);
                    return;
                }

                // Otherwise, show complete dialog
                modalController.complete();
            })
            .catch((err) => {
                modalController.showErr(err);
            });
    }

    function startFormatFolderNames() {
        if (state.directory.trim() === "") {
            modalController.showErr("Please select a target folder first.");
            return;
        }

        modalController.loading();

        FormatFoldersName(state.directory)
            .then((resp) => {
                console.log(JSON.stringify(resp, null, 4));

                // Check if any error occur
                if (resp.errorMessage !== "") {
                    modalController.showErr(resp.errorMessage);
                    return;
                }

                // Otherwise, show complete dialog
                modalController.complete();
            })
            .catch((err) => {
                modalController.showErr(err);
            });
    }

    /** Start automation action to rename all .cbz files in the selected directory to .zip. */
    function startRenameCbzToZip() {
        if (state.directory.trim() === "") {
            modalController.showErr("Please select a target folder first.");
            return;
        }

        modalController.loading();

        RenameCbzToZip(state.directory)
            .then((resp) => {
                console.log(JSON.stringify(resp, null, 4));

                // Check if any error occur
                if (resp.errorMessage !== "") {
                    modalController.showErr(resp.errorMessage);
                    return;
                }

                // Otherwise, show complete dialog
                modalController.complete();
            })
            .catch((err) => {
                modalController.showErr(err);
            });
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
            <ListGroup className="mb-3 w-75 mx-auto">
                <AutomationActionItem
                    title="Rename .cbz to .zip"
                    description="Scan and rename all .cbz files in the selected directory to .zip."
                    buttonText="Run"
                    disabled={state.directory.trim() === ""}
                    onClick={startRenameCbzToZip}
                />

                <AutomationActionItem
                    title="Format folder names"
                    description="Format all comic folder to standard name."
                    buttonText="Run"
                    disabled={state.directory.trim() === ""}
                    onClick={startFormatFolderNames}
                />

                <AutomationActionItem
                    title="Generate Comicinfo.xml"
                    description="This will help you to auto generate ComicInfo.xml as possible. This will only add value if file is already exist."
                    buttonText="Generate"
                    disabled={state.directory.trim() === ""}
                    onClick={startAutoGenerateComicinfo}
                />
            </ListGroup>
        </div>
    );
}
