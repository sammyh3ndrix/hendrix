# R with everything the analysis needs, at fixed versions. Built by `task data:priors`.
FROM rocker/r-ver:4.5.1

# Quarto 1.8 renders the methodology report.
RUN QUARTO_VERSION=1.8.25 /rocker_scripts/install_quarto.sh \
    && install2.r --error --ncpus 4 arrow ggplot2 jsonlite knitr rmarkdown

RUN useradd --create-home analyst
USER analyst
WORKDIR /work
