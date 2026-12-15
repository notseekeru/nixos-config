{ lib, buildGoModule }:
buildGoModule {
  pname = "tmux-repo";
  version = "0.1.0";
  src = ./.;
  vendorHash = null;
  doCheck = true;
  checkPhase = ''
    runHook preCheck
    go build -o tmux-repo-self-test .
    ./tmux-repo-self-test --self-test
    runHook postCheck
  '';
  meta = {
    mainProgram = "tmux-repo";
    license = lib.licenses.mit;
    platforms = lib.platforms.linux;
  };
}
