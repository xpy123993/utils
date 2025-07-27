# 重复文件查找工具

这是一个用于查找和删除重复文件的命令行工具。

## 使用步骤

该工具的使用分为三个步骤：

1.  **生成元数据**: 扫描指定目录，为每个文件生成一个包含路径、大小和哈希值的元数据，并将其保存到一个 JSON 文件中。
2.  **试运行 (Dry Run)**: 分析元数据文件，找出重复的文件，并打印出建议删除的文件列表，但实际上不执行任何删除操作。
3.  **执行删除**: 分析元数据文件，找出并删除重复的文件。

### 1. 生成元数据

使用 `scan` 子命令来扫描文件夹并生成元数据文件。

**命令格式:**

```bash
go run . scan <要扫描的目录> <输出的元数据文件名.json>
```

**示例:**

```bash
go run . scan /path/to/your/folder metadata.json
```

此命令会扫描 `/path/to/your/folder` 目录下的所有文件，并将它们的元数据（路径、大小、哈希值）并保存到 `metadata.json` 文件中。

### 2. 试运行 (Dry Run)

在真正删除文件之前，可以使用 `find` 子命令进行一次试运行，查看哪些文件会被识别为重复文件并建议删除。

**命令格式:**

```bash
go run . find <元数据文件名.json>
```

**示例:**

```bash
go run . find metadata.json
```

该命令会读取 `metadata.json` 文件，分析其中的哈希值，如果发现有多个文件的哈希值相同，就会在终端打印出这些文件，并提示建议删除其中的副本。

### 3. 执行删除

确认试运行的结果符合预期后，可以添加 `-remove` 标志来实际执行删除操作。

**命令格式:**

```bash
go run . find -remove <元数据文件名.json>
```

**示例:**

```bash
go run . find -remove metadata.json
```

此命令会读取 `metadata.json` 文件，找到重复的文件，并保留每个文件集的最后一个文件，删除其他所有副本。

## 命令帮助

你也可以使用 `help` 命令来查看每个子命令的详细帮助信息。

```bash
go run . help scan
go run . help find
```

## Synology NAS 使用案例

您也可以在 Synology NAS 上通过计划任务来运行此工具。

### 1. 编译程序

首先，您需要根据您的 NAS 的 CPU 架构来交叉编译此程序。请先确认您的 NAS 使用的是 `amd64`, `arm64` 还是其他架构。

使用以下命令进行编译（请将 `GOARCH` 的值替换为您 NAS 的实际 CPU 架构）：

```bash
# 适用于 64-bit x86 (Intel/AMD) 架构
GOOS=linux GOARCH=amd64 go build -o folder-dedup .

# 适用于 64-bit ARM 架构
# GOOS=linux GOARCH=arm64 go build -o folder-dedup .
```

### 2. 上传到 NAS

将编译好的 `folder-dedup` 可执行文件上传到您 NAS 上的一个文件夹，例如 `/volume1/scripts`。

### 3. 创建计划任务

在 Synology DSM 中，进入 “控制面板” -> “任务计划”，然后可以创建不同的任务用于试运行和实际删除。

#### 3.1 试运行 (Dry Run) 并查看结果

强烈建议先进行试运行，检查哪些文件会被标记为重复。

1.  **创建用于存放结果的文件夹**: 在 File Station 中，创建一个文件夹用于存放任务的输出日志，例如 `/volume1/scripts/logs`。
2.  **创建试运行任务**:
    *   在“任务计划”中，创建一个新的“用户定义的脚本”。
    *   **常规**: 任务命名为 “Dedupe Dry Run”。
    *   **任务设置**:
        *   勾选 “发送运行详情到电子邮件” (可选，推荐)。
        *   在 “用户定义的脚本” 中粘贴以下命令:
            ```bash
            # 脚本和文件路径
            SCRIPT_PATH="/volume1/scripts/folder-dedup"
            SCAN_DIR="/volume1/photos" # 修改为你要扫描的目录
            METADATA_FILE="/volume1/scripts/metadata.json"

            # 步骤 1: 扫描 (如果需要，可以和find分开)
            $SCRIPT_PATH scan $SCAN_DIR $METADATA_FILE

            # 步骤 2: 查找重复项 (无 -remove)
            echo "--- Dry Run: 以下为建议删除的文件 ---"
            $SCRIPT_PATH find $METADATA_FILE
            ```
    *   **配置结果导出**: 在“任务设置”页面的底部，点击“设置”，然后勾选“将运行结果保存到文件”，并选择您之前创建的日志文件夹 (`/volume1/scripts/logs`)。
3.  **运行并检查结果**:
    *   主动运行此任务，然后点击操作-查看结果。
    *   打开日志文件，检查其中列出的“建议删除的文件”是否符合您的预期。

#### 3.2 执行删除

确认试运行结果无误后，您可以创建另一个任务来执行真正的删除操作。

1.  **创建删除任务**:
    *   创建一个新的“用户定义的脚本”，可命名为 “Dedupe Remove Action”。
    *   **警告**: 此任务会 **永久删除** 文件，请谨慎操作。
    *   在 “用户定义的脚本” 中粘贴以下命令:
        ```bash
        # 脚本和文件路径
        SCRIPT_PATH="/volume1/scripts/folder-dedup"
        SCAN_DIR="/volume1/photos" # 确保这里的路径和Dry Run中的一致
        METADATA_FILE="/volume1/scripts/metadata.json"

        # 步骤 1: 扫描 (确保元数据是更新的)
        $SCRIPT_PATH scan $SCAN_DIR $METADATA_FILE

        # 步骤 2: 查找并 **删除** 重复文件
        echo "--- Remove Action: 开始删除重复文件 ---"
        $SCRIPT_PATH find -remove $METADATA_FILE
        ```
2.  **计划执行**: 为此任务设置一个合适的运行计划，例如在您确认过 Dry Run 结果之后手动运行，或者设置为一个不频繁的自动计划。

通过这种方式，您可以安全地检查哪些文件将被删除，然后再执行实际的清理操作。
