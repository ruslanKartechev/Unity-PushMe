## Unity-PushMe
A small helper CLI tool to push large unity-engine repositories to git. Scans the repo, splits the files into 'batches' and pushes them one by one, dodging the 2GB git push limit. 

NOTE: The tool assumes you are using git LFS and have a .gitattribues file. Large files axceeding a given limit will be appended there.
#### How it works
Provided a --path to a Unity project, the program iterates over all the files inside the 'Assets' directory and groups then so that a group's total size does not exceed a given maximum value (200 MB default). The program then output a shell script (.bash or .ps1) with a sequence of git commands to push all the files batch by batch. The branch is the current branch set in git (HEAD). To push the repo to git, simply run the created script. By default, the script will in inside of your project directory.

#### Build
Written completely in GO. Meant to be a single executable. 
Either download the executable (pushme.exe) via git releases or build from source using 'go build'

#### How to Use
cd YOUR_EXECUTABLE_DIRECTORY

For help type:
.\pushme -- help

Use Example:
.\pushme --path "C:\Repositories\MyUniutyProject" --maxBatchSize 200 --maxFile 50

Mandatory argument: --path YOUR_REPO_PATH

Optional aruments: 
'--maxBatchSize SIZE' Defaults to 200 MB. Defines the maximum batch size in megabytes. The files will be grouped so that the push size does not exceed this value.
'--maxFile SIZE' Default: 49 MB. Defines maximum file size after which the file is appended to .gitattribues. 
'--findlarge' Default: true. Whether to find fiels that are too large and append them to LFS
'--push' Default: true. Whether to create a script output file to run git commands or not. (probably useless without this)
'--fresh' Defualt: false. Whether to add '--force' argument to the first push command. Only use this to overwrite an existing repo.

