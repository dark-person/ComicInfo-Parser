import "./ExportCbzPage.css";

// React
import { useEffect, useState } from "react";

// React Component
import Button from "react-bootstrap/Button";
import Form from "react-bootstrap/Form";

// Project Component
import { ColoredCheckBox, ColoredRadio } from "@/components/ColoredFormCheck";
import FolderSelector from "@/components/FolderSelector";
import { type ModalControl } from "@/controls/ModalControl";
import { basename } from "@/filename";

// Wails
import type { ComicInfo } from "@bindings/comicinfo/models";
import { ExportMethod } from "@bindings/definitions/models";
import {
    ExportCbzOnly,
    ExportCbzWithDefaultWrap,
    ExportCbzWithWrap,
    GetDefaultOutputDirectory,
    RunSoftDelete,
    SuggestCustomWrapFolderName,
} from "@bindings/services/comicservice";

/** Props Interface for ExportCbzPage */
type ExportCbzPageProps = {
    /** The comic info content. */
    comicInfo: ComicInfo | undefined;
    /** The directory of original input, contains comic images. */
    originalDirectory: string | undefined;
    /** Modal Controller. */
    modalControl: ModalControl;
    /** Export method to be used. */
    exportMethod: ExportMethod;
    /** Method to set export method as react hook. */
    setExportMethod: (val: ExportMethod) => void;
    /** Delete after export. */
    deleteAfterExport: boolean;
    /** Method to set delete after export as react hook. */
    setDeleteAfterExport: (val: boolean) => void;
};

/** The page to export comic info to cbz/xml file. */
export default function ExportCbzPage({
    comicInfo: info,
    originalDirectory,
    modalControl,
    exportMethod,
    setExportMethod,
    deleteAfterExport,
    setDeleteAfterExport,
}: Readonly<ExportCbzPageProps>) {
    // Since this is the final step, could ignore the interaction with App.tsx
    const [defaultDir, setDefaultDir] = useState<string>("");
    const [exportDir, setExportDir] = useState<string>("");
    const [customWrap, setCustomWrap] = useState<string>("");

    // Set the export directory to input directory if it exists
    useEffect(() => {
        // Ignore undefined directory
        if (originalDirectory === undefined) {
            return;
        }

        // Load config from file
        void GetDefaultOutputDirectory(originalDirectory).then((dir: string) => {
            setDefaultDir(dir);
            setExportDir(dir);
        });

        // Load custom wrap folder suggestion
        SuggestCustomWrapFolderName(originalDirectory)
            .then((dir) => setCustomWrap(dir))
            .catch((err) => {
                console.error(err);
                setCustomWrap(basename(originalDirectory)); // Ensure never blank
            });
    }, [originalDirectory]);

    /**
     * Handler for click export .cbz only, export path will be the folder chosen by file chooser.
     * @param isWrap is using wrap folder. If true, then export will include a folder warping cbz file, otherwise only cbz file will be exported.
     * @returns nothing
     */
    function handleExportCbz() {
        if (originalDirectory === undefined) {
            console.error("No original directory");
            return;
        }

        if (info === undefined) {
            console.error("No original comicinfo");
            return;
        }

        // Open Modal
        modalControl.loading();

        // Decide which promise to use
        let promise: Promise<string>;

        switch (exportMethod) {
            case ExportMethod.ExportMethodOnlyCBZ:
                promise = ExportCbzOnly(originalDirectory, exportDir, info);
                break;

            case ExportMethod.ExportMethodDefaultWrapCBZ:
                promise = ExportCbzWithDefaultWrap(originalDirectory, exportDir, info);
                break;

            case ExportMethod.ExportMethodCustomWrapCBZ:
                if (customWrap === "") {
                    modalControl.showErr("Custom Wrap folder cannot be empty");
                    return;
                }

                promise = ExportCbzWithWrap(originalDirectory, exportDir, customWrap, info);
                break;

            default:
                modalControl.showErr("Unhandled export method");
                return;
        }

        // Start running
        void promise.then((msg) => {
            console.log(`cbz return: '${msg}'`);

            if (msg !== "") {
                modalControl.showErr(msg);
                return;
            }

            // Early return if no need to do anything
            if (!deleteAfterExport) {
                modalControl.completeAndReset();
                return;
            }

            // Run soft deletion if necessary
            if (deleteAfterExport) {
                console.log("Start soft deletion");

                void RunSoftDelete().then((errMsg: string) => {
                    if (errMsg !== "") {
                        modalControl.showErr(errMsg);
                        return;
                    }

                    modalControl.completeAndReset();
                });
            }
        });
    }

    return (
        <div id="Export-Panel" className="mt-2">
            {/* Main Content of this panel */}
            <h5 className="mb-4">Export to .cbz</h5>

            {/* File Chooser */}
            <FolderSelector
                className={"mb-3"}
                label={"Export Folder"}
                directory={exportDir}
                setDirectory={setExportDir}
                defaultDirectory={defaultDir}
            />

            {/* Radio Buttons */}
            <div className="mx-auto ps-9em pe-3em">
                <ColoredRadio
                    id="export-type-cbz"
                    name="export-type"
                    color="dark-orange"
                    label={"Export .cbz file only"}
                    checked={exportMethod === ExportMethod.ExportMethodOnlyCBZ}
                    onChange={() => setExportMethod(ExportMethod.ExportMethodOnlyCBZ)}
                />
                <ColoredRadio
                    id="export-type-wrapped"
                    name="export-type"
                    color="dark-green"
                    label={"Export .cbz wrapped by default folder"}
                    checked={exportMethod === ExportMethod.ExportMethodDefaultWrapCBZ}
                    onChange={() => setExportMethod(ExportMethod.ExportMethodDefaultWrapCBZ)}
                />
                <ColoredRadio
                    id="export-type-custom-wrapped"
                    name="export-type"
                    color="dark-blue"
                    label={"Export .cbz wrapped by custom folder"}
                    checked={exportMethod === ExportMethod.ExportMethodCustomWrapCBZ}
                    onChange={() => setExportMethod(ExportMethod.ExportMethodCustomWrapCBZ)}
                />

                {exportMethod === ExportMethod.ExportMethodCustomWrapCBZ && (
                    <Form.Control
                        className="ms-1-5em"
                        type="text"
                        value={customWrap}
                        onChange={(e) => setCustomWrap(e.currentTarget.value)}
                    />
                )}
            </div>

            {/* Button to Export. Use d-grid to create block button, use w-25 to smaller size. */}
            <div className="mt-4">
                <Button variant="success" id="btn-export" className="w-25" onClick={() => handleExportCbz()}>
                    Export
                </Button>
            </div>

            {/* Checkbox to soft deletion */}
            <div className="d-flex justify-content-center mt-2">
                <ColoredCheckBox
                    id="soft-deletion"
                    name="soft-deletion"
                    color="dark-red"
                    label="Soft Delete after export"
                    checked={deleteAfterExport}
                    onChange={() => setDeleteAfterExport(!deleteAfterExport)}
                />
            </div>
        </div>
    );
}
