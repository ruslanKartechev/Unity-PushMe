package main

import (
	"fmt"
	"os"
	"context"
	"os/signal"
	"syscall"
	"strings"
	"strconv"
	"errors"
	"container/list"
	"path/filepath"
	"time"
)



type InputArgs struct {
	path          string // Path to the repo with .git or a directory inside
	maxBatchSize int    // Maximum size of the push batch. Default: 200 mb
	maxFileSize   	int    // Files with size larger than this value are added to .gitattributes. Default: 149
	findlarge     bool   // Separate large files into a separate repo. Default: true
	fresh         bool   // Start pushing from scratch with --force on the first push. Default: false
	push          bool   // Start push process (via bash or PS script)? Default false
	help 		  bool
	branchName 	string
}


type State struct {
	repoPath string
	outputPath string

	batches    *list.List
	largeFiles []string
	headBatch *Batch
	maxBatchSize int64
	maxFileSize int64
	branchName string
}

type TalkChannel struct{
	completed bool
	hasErrors bool
	err error
}

// Global variabls
var programState *State;
var inputArgs *InputArgs;
var timeWaiting float32 = 0.0;
var outputFileName string = "push_batches.ps1";


func GetArgsObj() *InputArgs {
	args := &InputArgs{
		path:          	"",
		maxBatchSize: 	200,
		maxFileSize:    149,
		findlarge:     	true,
		fresh:         	false,
		push:          	false,
		branchName:		"main",
	}
	return args
}

// Returns (Success?, ParsedValue)
func tryParseBool(str string) (bool, bool){
	if(len(str) > 5) {  // string is longer than false (5 characters)
		return false, false
	}
	isTrue := strings.EqualFold(str, "true")
	if(isTrue){
		return true, true
	}
	isFalse := strings.EqualFold(str, "false")
	if(isFalse){
		return true, false
	}
	
	i, err := strconv.Atoi(str)
	if(err == nil){
		isTrue := i > 0;
		return true, isTrue 
	}
	return false, false
}

func tryParseInt(str string) (bool, int){
	i, err := strconv.Atoi(str)
	if(err == nil){
		return true, i
	}
	return false, 0
}

func isStringPossiblePath(path string)bool{
	c1 := strings.HasPrefix(path, "-")

	if(c1 == true){
		return false;
	}

	_, err := strconv.Atoi(path)
	if(err == nil){
		return false;
	}

	return true;
}

func parseCommandArgs(cmdArgs []string) (*InputArgs, error){
	argsParsed := GetArgsObj()

	len := len(cmdArgs);

	for i:= 1; i < len; i++{
		str := cmdArgs[i]
		switch str {
		case "--help":
			argsParsed.help = true
			i = len + 1
			break;
			
		case "--path":
			// fmt.Println("Found arg: --path")
			var pathVal string = cmdArgs[i+1]
			if(isStringPossiblePath(pathVal)){
				argsParsed.path = pathVal
				i++
			} else{
				argsParsed.path = "";
			}
		case "--maxBatchSize":
			didParse, maxBatchSize := tryParseInt(cmdArgs[i+1])
			if didParse {
				argsParsed.maxBatchSize = maxBatchSize
			} else {
				err := errors.New("Failed to parse 'maxBatchSize' argument")
				return argsParsed, err
			}
		case "--maxFile":
			didParse, maxFileSize := tryParseInt(cmdArgs[i+1])
			if(didParse){
				argsParsed.maxFileSize = maxFileSize
			} else {
				err := errors.New("Failed to parse 'maxFileSize' argument")
				return argsParsed, err
			}
		
		case "--branch":
			argsParsed.branchName = cmdArgs[i+1];

		case "--findlarge":
			// fmt.Println("Found arg: --findlarge")
			didParse, flagFindLarge := tryParseBool(cmdArgs[i+1])
			if(didParse){
				argsParsed.findlarge = flagFindLarge
			} else {
				err := errors.New("Failed to parse 'findlarge' argument")
				return argsParsed, err
			}
		case "--fresh":
			// fmt.Println("Found arg: --fresh")
			argsParsed.fresh = true
		case "--push":
			// fmt.Println("Found arg: --push")
			argsParsed.push = true
		default:
			break;			
		}
	}
	return argsParsed, nil
}

func makeStateObj(path string, batchSize int, maxFileSize int) *State{
	state := &State{
		batches: list.New(),
		largeFiles: make([]string, 0, 512),
		maxBatchSize: int64(batchSize),
		maxFileSize: int64(maxFileSize),
		repoPath: path}
	return state
}



func findGitRepoDir(path string) (string, error){
	var found bool = false
	absPath, err := filepath.Abs(path)
	if(err != nil){
		return "", errors.New("Failed to get absolute path")
	}
	var it int = 0
	const max int = 1024
	for(!found && it < max){
		it++
		info, _ := os.Stat(absPath)

		if(!info.IsDir()){
			absPath = filepath.Dir(absPath)
			found = false
			continue
		}
		gitPath := filepath.Join(absPath, ".git")
		gitFileInfo, gitErr := os.Stat(gitPath)
		if(gitErr == nil && gitFileInfo.IsDir()){
			found = true
			break
		}else{
			absPath = filepath.Dir(absPath)
		}
	}
	if(it >= max){
		return "", errors.New("ITERATIONS COUNT reached max")
	}
	if(!found){
		return "", errors.New("Error. Does this directory exist?")
	}
	return absPath, nil
}




func parseInputs() error{
	var cmdArgs []string = os.Args
	
	if(len(cmdArgs) < 2){
		fmt.Println("Please provide necessary arguments. Type --help")

		return errors.New("Not enough arguments provided");
	}
	
	parsed, err := parseCommandArgs(cmdArgs)
	inputArgs = parsed;
	if(parsed.help == true){
		return nil
	}
	if(len(parsed.path) < 4){
		fmt.Printf("\x1b[31mCritical Error! Failed to parse directory path! \x1b[0m\n")
		return errors.New("Failed")
	}
	_, err = os.Stat(parsed.path)
	if(err != nil){
		fmt.Printf("\x1b[31mCritical Error! Failed to parse directory path! \x1b[0m\n")
		return errors.New("Failed")
	}
	if(os.IsNotExist(err)){
		fmt.Printf("\x1b[31mCritical Error! The directory does not exist! \x1b[0m\n")
		return errors.New("Failed")
	}
	return nil
}


func playing_wait_animation(ctx context.Context, channel chan TalkChannel){
	const waitTimeoutMS = 100	
	ticker := time.NewTicker(waitTimeoutMS * time.Millisecond)
	defer ticker.Stop();
	for{
		select{
		case res := <-channel:
			if(res.completed){
				
				fmt.Println("UI recieved completed signal");
			}
		case <-ticker.C:
			timeWaiting += waitTimeoutMS;
			sec := float32(timeWaiting / 1000.0);
			var outputStr string = fmt.Sprintf("\r...Working for %.1f sec...", sec)
			fmt.Printf(outputStr)
		}
	}
}


func log_help(){
	// yellow color \033[33m
		// blue color \033[34m
		// white color \033[0m
		// cyan color \u001b[36m
		// green color \033[32m

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("\x1b[36m --path:\033[0m          Directory of your projects git repo \033[0m \n"))
		sb.WriteString(fmt.Sprintf("\x1b[36m --branch:\033[0m		 Push branch name \033[0m \n"))
		
		sb.WriteString(fmt.Sprintf("\x1b[36m --maxBatchSize:\033[0m  Maximum size of a push batch (200 Mb by default) \033[0m \n"))
		sb.WriteString(fmt.Sprintf("\x1b[36m --maxFile:\033[0m       Maximum files size. If size is above this value, it will be added to gitattributes (100 Mb by default) \033[0m \n"))
		sb.WriteString(fmt.Sprintf("\x1b[36m --findlarge:\033[0m     Find large files and add them git-lfs (True by default) \033[0m \n"))
		sb.WriteString(fmt.Sprintf("\x1b[36m --fresh:\033[0m         Push the repo as new. Will add --force flag for the first batcn. (False by default)%d MB \033[0m \n"))
		sb.WriteString(fmt.Sprintf("\x1b[36m --push:\033[0m          Create a pushme.bash script to run git (True by default) %d MB \033[0m \n"))
		fmt.Printf(sb.String())
}



func main(){
	
	main_text() // run CLI only
	//main_tui() // run the TUI version
}



// run the CLI only
func main_text() {
	errInput := parseInputs()
	if(errInput != nil){
		log_help()
		return
	}

	if(inputArgs.help){
		log_help()
		return;
	}else{
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("\x1b[32m- RepoPath:     \033[0m  %s\n", inputArgs.path))
		sb.WriteString(fmt.Sprintf("\x1b[32m- FindLarge:    \033[0m  %t\n", inputArgs.findlarge))
		sb.WriteString(fmt.Sprintf("\x1b[32m- Push:         \033[0m  %t\n", inputArgs.push))
		sb.WriteString(fmt.Sprintf("\x1b[32m- Fresh:        \033[0m  %t\n", inputArgs.fresh))
		sb.WriteString(fmt.Sprintf("\x1b[32m- MaxFile:      \033[0m  %d MB\n", inputArgs.maxFileSize))
		sb.WriteString(fmt.Sprintf("\x1b[32m- PushBatchSize:\033[0m  %d MB\n", inputArgs.maxBatchSize))
		fmt.Printf(sb.String())
	}

	repoPath, err := findGitRepoDir(inputArgs.path)
	if(err != nil){
		fmt.Println("\x1b[31m" + err.Error() +"\033[0m")
		return
	}
	fmt.Println("Gir repo directory found: ", repoPath)
	
	programState = makeStateObj(repoPath, inputArgs.maxBatchSize, inputArgs.maxFileSize)
	programState.outputPath = filepath.Join(repoPath, outputFileName);

	ctx, cancel := context.WithCancel(context.Background()) // create new context with a cancel() function
	sigKillChan := make(chan os.Signal, 1) // make Signal listening channel
	signal.Notify(sigKillChan, os.Interrupt, syscall.SIGTERM) // 'subscribe' to SIGTERM with the channel above

	channel := make(chan TalkChannel) // channel to communicate between main logic and interface

	go batch_files_in_repo(ctx, channel, programState)
	go playing_wait_animation(ctx, channel)

	// Lambda to wain on the sigKillChan channel to then cancel() the 'ctx' to stop all goroutines
	go func() {
		<-sigKillChan
		fmt.Println("\n Process Killed \n")
		cancel()
	}()

	res := <-channel
	err = res.err
	if(err == nil){
		fmt.Println("")
		fmt.Println("Success")
		fmt.Println("Number of batches: ", programState.batches.Len())
		fmt.Println("Number of large files: ", len(programState.largeFiles))
	} else {
		var outputStr string = "Failed with error:";
		outputStr += err.Error();
		fmt.Println(outputStr)
	}


}
