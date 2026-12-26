# Git command sheet

Run these from the repository folder.

```powershell
git status
git diff
git add <file>
git commit -m "describe the change"
git log --oneline --graph --decorate
git switch -c <branch-name>
git switch main
git merge <branch-name>
git push origin main
git clone <repository-url> <folder-name>
git pull
```

For a merge conflict, edit the conflicted file to keep the intended content, save it, then run `git add <file>` and `git commit` to finish the merge.
