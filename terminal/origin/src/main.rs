use abakuc_origin::Project;
use std::{env, io, path::Path};

fn main() -> io::Result<()> {
    let args: Vec<_> = env::args().skip(1).collect();
    let [name, version, revision, description, website, repository] = args.as_slice() else {
        return Err(io::Error::other(
            "usage: abakuc-origin NAME VERSION REVISION DESCRIPTION WEBSITE REPOSITORY",
        ));
    };
    let score = env::var_os("ABAKUC_ORIGIN_SCORE");
    Project {
        name,
        version,
        revision,
        description,
        website,
        repository,
    }
    .standalone(score.as_deref().map(Path::new))
}
