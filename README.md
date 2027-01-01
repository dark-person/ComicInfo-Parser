# ComicInfo Parser

A simple GUI for create `ComicInfo.xml` and `.cbz` archive at easy way.

## About

[ComicInfo.xml](https://anansi-project.github.io/docs/comicinfo/documentation) is a metadata for manga/comic. It is used in some self-hosted app, e.g. `komga`.

## Feature Available

### Preview generated ComicInfo

After select folder for generate `ComicInfo.xml`, a preview page will appear. User can change content before export real `ComicInfo.xml`.

When there has existing `ComicInfo.xml` file in selected folder, GUI will load existing `ComicInfo.xml` data instead of create a new one.

Currently, this project supports fields:

- `Title`, `Number`, `Summary`, `Year/Month/Day`, `Web`, `GTIN`
- ALL Creator fields: `Writer`, `Translator` .etc
- `Characters`, `Teams`, `Locations` (Notable Entity)
- `Tags` with GUI to edit & view
- `Series`, `Volume`, `Count`
- `AgeRating`, `Manga` with Enum values supported
- `Genre`, `LanguageISO`
- `SeriesGroup`, `AlternateSeries`
- `AlternateNumber`, `AlternateCount`
- `StoryArc`, `StoryArcNumber`

| ![Select Folder](screenshots/select.png)    | ![Preview Page](screenshots/input_book.png) |
| ------------------------------------------- | ------------------------------------------- |
| ![Enum Support](screenshots/input_enum.png) | ![Tag View](screenshots/input_tag.png)      |

By "Save" button, you can generate `ComicInfo.xml` file in selected folder automatically.

### Use inputted values

Every timer user export comicinfo (in non-automation action), the input value will be save to local database file automatically.

User can use these values when they generate another comicinfo, with easy-to-use GUI.

Currently, this feature support below fields:

- `Genre`
- `Writer`
- `Publisher`
- `Translator`
- `Tags`
- `Characters`
- `Teams`
- `Locations`

More field will be added in near future.

<img src="screenshots/select_ui_demo.gif" width="75%" height="75%">

### Auto fill values

Each time when generate comicinfo file, program will try to auto fill some values depends on folder name of selected folder.

Folder name will be split to some keywords by space characters, and only fill value when keywords is same with inputted values in local database.

Currently, this feature support below fields:

- `Genre`
- `Writer`
- `Publisher`
- `Translator`
- `Tags`
- `Characters`
- `Teams`
- `Locations`

You can view and search the value that will be used in "Autofill" Tag.

<img src="screenshots/view_autofill.png" width="75%" height="75%">

#### Triggers

Advanced user can use `triggers` table in database to define keyword alias and its behavior.

For example, to auto fill `me-value` to `Genre` when detect `my-value` in book name, user require to:

1. Create `me-value` row in `word_store` table, with `category_id` for genre field
2. Create `my-value` row in `triggers` table, with `word_id` in `word_store` table

User should use software with GUI to perform CRUD for database.

#### Date File

Program can also auto fill `Year`, `Month`, and `Day` by placing a temporary file (with **no file extension**) inside the comic folder.

Supported filename formats:

| Format     | Example    | Fields Filled          |
| ---------- | ---------- | ---------------------- |
| `yyyy`     | `2026`     | `Year`                 |
| `yyyyMM`   | `202612`   | `Year`, `Month`        |
| `yyyyMMdd` | `20261206` | `Year`, `Month`, `Day` |

For example:

```
{comic-title}/
├─ 20261206
├─ {...images file}
```

> [!NOTE]
>
> - The date file will be **automatically removed** after it is read.
> - Only one date file is allowed per comic folder; if multiple valid date files are found, they will be ignored.

### Option to Export ComicInfo

After preview & press button to export, User can defined export folder, and export in following options:

- `.cbz` file ONLY
- `.cbz` with `komga` folder structure, using book name as folder name
- `.cbz` with `komga` folder structure, using custom folder name

| ![Export UI](screenshots/export.png) | ![Custom Export](screenshots/export_custom.png) |
| ------------------------------------ | ----------------------------------------------- |

#### Custom Folder Name Suggestion

The custom folder name will auto filled with a suggested folder name, that removed user-configured user-configured unwanted words from the original folder name.

To manage unwanted words in the UI, go to **Settings** → **General** → **Manage unwanted words** and click **Manage**. User can add/delete words from that UI.

| ![Export UI](screenshots/settings.png) | ![Custom Export](screenshots/unwanted_words.png) |
| -------------------------------------- | ------------------------------------------------ |

#### Soft Delete after export

If user has configured a trash bin (specified for this program), then they can tick "Soft delete after export" option.

This option will move current working comic folder to user defined trash bin when a successful export process completed.

### Quick Export (Komga Only)

Ignore preview section and generate `.cbz` with `komga` folder structure directly.

Default export location is inside selected folder. Export location can be changed by configuration ONLY.

The file structure will be:

```
{export-folder OR selected folder}/
├─ {comic-title}/
│  ├─ {comic-title}.cbz
│  │  ├─ {...images file}
│  │  ├─ ComicInfo.xml
```

User can directly copy `{comic-title}/` folder to `komga` comic directory.

### Automation

Provide batch actions for all comic folders in the given directory:

- **Format folder names**: Rename all comic folders in the selected directory to a standard format using the default rules:
    - Replace CJK and full-width square brackets (`【】`, `［］`) with ASCII brackets (`[]`)
    - Add spaces before `[` / `(` and after `]` / `)`
    - Join `) ]` into `)]`
    - Remove spaces around the full-width vertical bar (`｜`)
    - Collapse duplicate whitespace into a single space and trim leading/trailing spaces
    - Remove empty brackets (`[]`, `()`)
    - Automatic numeric suffix (`-1`, `-2`, ...) for existing older to avoid overwriting existing folders.
- **Generate `ComicInfo.xml`**: Auto generate `ComicInfo.xml` for all comic folders in the selected directory.
- **Rename `.cbz` to `.zip`**: Scan and rename all `.cbz` files in the selected directory to `.zip`.
- **Flatten folder structure**: Recursively find all valid comic folders and `.cbz` files in the selected directory and move them directly into the selected root directory.
    - Existing comic folder name conflicts are resolved with a numeric suffix (`-1`, `-2`, ...).
    - Non-comic folders, other files, and leftover empty directories are not removed.
- **Delete empty folders**: Iteratively delete all empty directories within the selected directory (include nested empty folders or target directory).

![Automation](screenshots/automation.png)

## Configuration

This program support some customizations by `.yaml` file configuration.

Your configuration file should like:

```
your-folder/
├─ ComicInfo-Parser.exe
├─ config.yaml
```

If no configuration is found, program will NOT create for yourself. Instead, it will use its default behavior.

You may found a sample of configuration file in `config-example.yaml`, and default values in `config-default.yaml`.

### Configuration Options

You should use absolute paths as possible. If folder is missing, then program will try to create for all folders.

| Field                     | Type    | Usage                                                                   | When value is empty                                |
| ------------------------- | ------- | ----------------------------------------------------------------------- | -------------------------------------------------- |
| `default`                 | struct  | storing default values for program                                      | N/a                                                |
| `default.export-folder`   | string  | default export folder path                                              | create inside input directory                      |
| `default.comic-folder`    | string  | default folder location when choose folder to create comicinfo          | Folder select UI will be empty                     |
| `default.export-method`   | string  | default method to export: `file` / `default-wrap` / `custom-wrap`       | `default-wrap`                                     |
| `delete-after-export`     | boolean | default to tick "Soft Delete After Export" checkbox                     | `false`                                            |
| `trash-bin`               | struct  | Store trash bin definition for soft-deletion                            | N/a                                                |
| `trash-bin.path`          | string  | path of program trash bin                                               | no soft-deletion operation                         |
| `database`                | struct  | Database related settings                                               | N/a                                                |
| `database.path`           | string  | path of database                                                        | use `{Home Directory}/comicInfo-parser/storage.db` |
| `metadata`                | struct  | Default Metadata values                                                 | N/a                                                |
| `metadata.default-number` | string  | `Number` in comicinfo                                                   | use empty value                                    |
| `log`                     | struct  | Log settings                                                            | N/a                                                |
| `log.level`               | string  | `trace`, `debug`, `info`, `warn`, `error`, `fatal`, `panic`, `disabled` | `info`                                             |
| `log.file`                | struct  | Optional log file output settings (console log is always enabled)       | N/a                                                |
| `log.file.enabled`        | boolean | enable or disable writing logs to a file without ANSI colors            | `false`                                            |
| `log.file.path`           | string  | path of log file                                                        | `./comicinfo-parser.log`                           |

## Data

All data will be stored in sqlite3 database, default location is at `{Home Directory}/comicInfo-parser/storage.db`.
User can specify database to use by config `database.path`.

### Backup

When database schema upgrade (e.g. v1 -> v2), a auto backup will be created in `{Home Directory}/comicInfo-parser/backup` folder.
