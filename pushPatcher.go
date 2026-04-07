package main

import (
	"fmt"
	"os"
	"bufio"
	"context"
	"io/fs"
	"strings"
	"path/filepath"
	"errors"
)


type Batch struct{
	files     []string
	totalSize int64
}


// Configs
var ignoredFileExtensions = []string{
	".csproj", ".unityproj", ".sln", ".temp", ".tmp", ".VC.db", ".pidb", 
	".user", ".userprefs", ".suo", ".mdb.meta", ".pdb.meta", ".pidb.meta", 
	".apk", ".aab", ".unitypackage", ".app", ".exe",
	"crashlytics-build.properties", "sysinfo.txt"}

var alwaysLargeFileExtentions = []string{
	".so", ".bundle", ".tif"}



func make_new_batch_object(programState *State) *Batch{
		batch := &Batch{files: make([]string, 0, 64), totalSize: 0}	
		programState.batches.PushBack(batch);
		return batch;
}


 func batch_files_in_repo(ctx context.Context, channel chan TalkChannel, state *State){
	assetsDir := filepath.Join(state.repoPath, "Assets")
	_, err := os.Stat( assetsDir )
	
	res := TalkChannel{ completed:   false, hasErrors:   false}
	if(err != nil){
		res.completed = true;
		res.hasErrors = true;
		res.err = err;
		channel <- res;
	}

	select {
	case <- ctx.Done():
		return 
	default:
		// Main job happenes here
		err = filepath.WalkDir(assetsDir, process_file)
		if(err != nil){
			res.completed = true;
			res.hasErrors = true;
			res.err = err;
			channel <- res;
		}
	
		if(inputArgs.push){
			didWrite := write_output_batches();
			if(!didWrite){
				res.completed = true;
				res.hasErrors = false;
				res.err = errors.New("Failed to write results to the files!");
				channel <- res;
				return;
			}
		}
		
		if(inputArgs.findlarge){
			dbgLine := fmt.Sprintf("Total large files count: %d", len(programState.largeFiles))
			fmt.Println(dbgLine);
		}
		
		res.completed = true;
		res.hasErrors = false;
		res.err = nil
		channel <- res;
	}
}


func process_file(path string, d fs.DirEntry, err error) error{
	if(err != nil){
		return nil
	}
	len := len(ignoredFileExtensions)
	for i := 0; i < len; i++{
		if(strings.HasSuffix(path, ignoredFileExtensions[i])){
			return nil
		}
	}
	if(programState.headBatch == nil){
		programState.headBatch = make_new_batch_object(programState);
	}
	info, err := os.Stat(path);
	if(err != nil){
		return nil
	}
	if(info.IsDir()){ // Skip directories
		return nil;
	}
	const kb int64 = 1024;
	const mb int64 = kb * kb;

	var sizeMb int64 = info.Size() / (mb)
	var newTotal int64 = programState.headBatch.totalSize + sizeMb;
	if(newTotal > programState.maxBatchSize){
		programState.headBatch = make_new_batch_object(programState);
		newTotal = sizeMb;
	}
	addedPath, parseError := filepath.Rel(programState.repoPath, path);
	if(parseError != nil){
		return nil
	}
	programState.headBatch.files = append(programState.headBatch.files, addedPath);
	programState.headBatch.totalSize = newTotal;
	if(sizeMb >= programState.maxFileSize){
		programState.largeFiles = append(programState.largeFiles, addedPath);
	}

	return nil
}

func write_large_files() bool{

	return false
}

func write_output_batches() bool{
	fmt.Printf("\n")
	var counter int = 0
	file, err := os.Create(programState.outputPath);
	if(err != nil){
		fmt.Println("[ERROR] failed to create output file!")
		return false
	}
	defer file.Close()
	writer := bufio.NewWriter(file);

	for e := programState.batches.Front(); e != nil; e = e.Next(){
		batch, ok := e.Value.(*Batch);
		if(!ok){
			fmt.Println("FAILED to cast!")
			return false
		}

		var sb strings.Builder
		sb.WriteString("git add ")
		for _, filePath := range batch.files {
			sb.WriteString(fmt.Sprintf("\"%s\"\n", filePath))
		}
		sb.WriteString("\n")

		var _, err = fmt.Fprintln(writer, sb.String())
		if(err != nil){
			return false
		}

		var commitLine = fmt.Sprintf("git commit -a -m \"Auto-push # %d \" ", counter)
		_, err = fmt.Fprintln(writer, commitLine)
		if(err != nil){
			return false
		}

		var pushLine = fmt.Sprintf("git push origin HEAD\n\n")
		_, err = fmt.Fprintln(writer, pushLine)
		if(err != nil){
			return false
		}

		counter++;
	}
	writer.Flush()
	return true;
}