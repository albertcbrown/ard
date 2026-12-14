plugins {
    kotlin("jvm") version "2.0.0"
}

dependencies {
    // implementation("commented.out:lib:0.0.1")
    implementation("org.apache.commons:commons-lang3:3.12.0")
    api('com.google.guava:guava:31.0-jre')
    testImplementation(libs.junit.jupiter)
    implementation(project(":core"))
    implementation(platform("org.example:bom:1.0"))
    implementation("org.example:dynamic:$exampleVersion")
    runtimeOnly("org.example:latest:+")
}
